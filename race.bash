#!/usr/bin/env bash
# Race + deadlock test: run the server first with `go run -race .`, then run this script.
set -u

URL="${URL:-http://localhost:8080}"
N="${N:-124}"
TOTAL_REQUESTS=1000
EXTRA_REQUESTS=$((TOTAL_REQUESTS - (7 * N + 2 * (N / 2) + 3)))
TIMEOUT=5 # seconds; a request that takes longer probably hit a deadlock

if (( EXTRA_REQUESTS < 0 )); then
  echo "FAIL: N=$N generates more than $TOTAL_REQUESTS requests." >&2
  exit 1
fi

c() { curl -s -o /dev/null --max-time "$TIMEOUT" "$@"; }

echo "1) Creating $N todos in parallel (POST)..."
for i in $(seq 1 "$N"); do
  c -X POST "$URL/todos" -H "Content-Type: application/json" \
    -d "{\"title\":\"todo $i\"}" &
done
wait

echo "2) Mixed PUT / DELETE / GET in parallel, including missing IDs..."
for i in $(seq 1 "$N"); do
  missing=$((100000 + i))

  c -X PUT "$URL/todos/$i" -H "Content-Type: application/json" \
    -d "{\"title\":\"updated $i\",\"completed\":true}" &
  c "$URL/todos/$i" &
  c "$URL/todos" &

  if (( i % 2 == 0 )); then
    c -X DELETE "$URL/todos/$i" &
    c -X DELETE "$URL/todos/$i" &   # same ID twice: one of them hits a missing ID
  fi

  c -X DELETE "$URL/todos/$missing" & # never existed: 404 path
  c -X PUT "$URL/todos/$missing" -H "Content-Type: application/json" \
    -d "{\"title\":\"ghost\",\"completed\":false}" &
  c "$URL/todos/$missing" &
done
wait

echo "3) Deadlock check: is the server still responding?"
code=$(curl -s -o /dev/null -w "%{http_code}" --max-time "$TIMEOUT" "$URL/todos")
if [[ "$code" != "200" ]]; then
  echo "FAIL: GET /todos did not answer within ${TIMEOUT}s (got '$code'). Likely a deadlock:"
  echo "      a handler returned without unlocking the mutex."
  exit 1
fi

echo "4) Sending $EXTRA_REQUESTS additional GET requests to reach $TOTAL_REQUESTS..."
for ((i = 0; i < EXTRA_REQUESTS; i++)); do
  c "$URL/todos" &
done
wait

code=$(curl -s -o /dev/null -w "%{http_code}" --max-time "$TIMEOUT" -X DELETE "$URL/todos/999999")
if [[ "$code" != "404" ]]; then
  echo "FAIL: DELETE of a missing ID returned '$code', expected 404."
  exit 1
fi

echo "5) Remaining todos:"
curl -s --max-time "$TIMEOUT" "$URL/todos"
echo
echo "PASS: server still responsive. Also check the server terminal: no 'WARNING: DATA RACE'."