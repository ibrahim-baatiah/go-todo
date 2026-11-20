for i in $(seq 1 50); do
  curl -s -X POST localhost:3000/todos -d "{\"title\":\"todo $i\"}" &
done
wait