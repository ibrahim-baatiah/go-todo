#!/usr/bin/env bash
# Race test: run the server first with `go run -race .`, then run this script.
set -u

URL="${URL:-http://localhost:3000}"
N="${N:-50}"

echo "1) Creating $N todos in parallel (POST)..."
for i in $(seq 1 "$N"); do
  curl -s -o /dev/null -X POST "$URL/todos" \
    -H "Content-Type: application/json" \
    -d "{\"title\":\"todo $i\"}" &
done
wait

echo "2) Mixed PUT / DELETE / GET in parallel..."
for i in $(seq 1 "$N"); do
  curl -s -o /dev/null -X PUT "$URL/todos/$i" \
    -H "Content-Type: application/json" \
    -d "{\"title\":\"updated $i\",\"completed\":true}" &
  curl -s -o /dev/null "$URL/todos/$i" &
  curl -s -o /dev/null "$URL/todos" &
  if (( i % 2 == 0 )); then
    curl -s -o /dev/null -X DELETE "$URL/todos/$i" &
  fi
done
wait

echo "3) Remaining todos:"
curl -s "$URL/todos"
echo
echo "Done. Check the server terminal: no 'WARNING: DATA RACE' = pass."