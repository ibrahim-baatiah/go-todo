package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"sync"
)

type Todo struct {
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

var (
	mu      sync.Mutex
	myTodos = []Todo{}
	nextId  = 1
)

// writeJSON sends any value as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("encode error:", err)
	}
}

// writeError sends {"error": "..."} as JSON.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func helloHandler(w http.ResponseWriter, req *http.Request) {
	w.Write([]byte("Hello, World!"))
}

// GET /todos → return all todos
func getTodos(w http.ResponseWriter, req *http.Request) {
	mu.Lock()
	todosCopy := slices.Clone(myTodos)
	mu.Unlock()

	writeJSON(w, http.StatusOK, todosCopy)
}

// POST /todos → create a todo from the JSON body
func addTodo(w http.ResponseWriter, req *http.Request) {
	var todo Todo
	if err := json.NewDecoder(req.Body).Decode(&todo); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if todo.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	mu.Lock()
	todo.Id = nextId
	nextId++
	todo.Completed = false
	myTodos = append(myTodos, todo)
	mu.Unlock()

	writeJSON(w, http.StatusCreated, todo)
}

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", helloHandler)
	mux.HandleFunc("GET /todos", getTodos)
	mux.HandleFunc("POST /todos", addTodo)

	log.Println("Starting server on :3000")
	log.Fatal(http.ListenAndServe(":3000", mux))
}
