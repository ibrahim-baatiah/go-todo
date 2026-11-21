package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Todo struct {
	Id int `json:"id"`
	Title string `json:"title"`
	Completed bool `json:"completed"`
}

var todoCache = make(map[int]Todo)
var nextId = 1

// 
var mu = sync.RWMutex{}

func main() {
	// Create a mux router, it handles routing of requests to the appropriate handler functions.
	mux := http.NewServeMux()

	// HandleFunc takes a pattern and a handler function. The pattern is the URL path, and the handler function is called when a request matches that pattern.
	mux.HandleFunc("/{$}", helloHandler)
	mux.HandleFunc("POST /todos", createTodoHandler)
	mux.HandleFunc("GET /todos", getAllTodosHandler)
	mux.HandleFunc("GET /todos/{id}", getTodoByIdHandler)
	mux.HandleFunc("PUT /todos/{id}", updateTodoHandler)
	mux.HandleFunc("DELETE /todos/{id}", deleteTodoHandler)

	// Start the HTTP server on port 8080 and use the mux router to handle incoming requests.
	log.Println("Starting server on :3000")
	log.Fatal(http.ListenAndServe(":3000", mux))
}

func helloHandler(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
}

func createTodoHandler(w http.ResponseWriter, req *http.Request) {
	// Declare a variable of type Todo to hold the incoming JSON data from the request body.
	var todo Todo
	// Use json.NewDecoder to read the request body and decode the JSON into the todo variable. If there's an error during decoding, respond with a 400 Bad Request status and an error message.
	err := json.NewDecoder(req.Body).Decode(&todo)
	if err != nil {
		http.Error(
			w,
			"Invalid JSON",
			http.StatusBadRequest,
		)
		return
	}
	
	// Check if the Title field of the todo is empty. If it is, respond with a 400 Bad Request status and an error message indicating that the title is required.
	if todo.Title == "" {
		http.Error(
			w,
			"Title is required",
			http.StatusBadRequest,
		)
		return
	}

	todo.Id = nextId
	nextId++
	todo.Completed = false
	mu.Lock()
	todoCache[todo.Id] = todo
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

func getAllTodosHandler(w http.ResponseWriter, req *http.Request) {
	// Create a slice to hold the todos. The slice is initialized with a capacity equal to the length of the todoCache map to optimize memory allocation.
	mu.RLock()
	todos := make([]Todo, 0, len(todoCache))
	// Iterate over the todoCache map and append each todo to the todos slice. This creates a copy of the todos in the cache, which is safe to use outside of the locked section.
	for _, todo := range todoCache {
		todos = append(todos, todo)
	}
	mu.RUnlock()
	// Set the Content-Type header to application/json to indicate that the response body will contain JSON data. Write a 200 OK status code to the response, and then encode the todos slice as JSON and write it to the response body.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(todos)
}

func getTodoByIdHandler(w http.ResponseWriter, req *http.Request) {
	// Extract the ID from the URL path.
	id, err := strconv.Atoi(req.PathValue("id"))
	// If the ID is not a valid integer, respond with a 400 Bad Request status and an error message indicating that the ID is invalid.
	if err != nil {
		http.Error(
			w,
			"Invalid ID",
			http.StatusBadRequest,
		)
		return
	}
	// Use a read lock to safely access the todoCache map and check if a todo with the given ID exists. If it does not exist, respond with a 404 Not Found status and an error message indicating that the todo was not found.
	mu.RLock()
	todo, ok := todoCache[id]
	mu.RUnlock()
	if !ok {
		http.Error(
			w,
			"Todo not found",
			http.StatusNotFound,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(todo)

}

func updateTodoHandler(w http.ResponseWriter, req *http.Request) {
	// Extract the ID from the URL path.
	id, err := strconv.Atoi(req.PathValue("id"))
	if err != nil {
		http.Error(
			w,
			"Invalid ID",
			http.StatusBadRequest,
		)
		return
	}

	mu.Lock()
	todo, ok := todoCache[id]
	if !ok {
		mu.Unlock()
		http.Error(
			w,
			"Todo not found",
			http.StatusNotFound,
		)
		return
	}
	var updatedTodo Todo
	if err := json.NewDecoder(req.Body).Decode(&updatedTodo); err != nil {
		mu.Unlock()
		http.Error(
			w,
			"Invalid JSON",
			http.StatusBadRequest,
		)
		return
	}

	if updatedTodo.Title == "" {
		mu.Unlock()
		http.Error(
			w,
			"Title is required",
			http.StatusBadRequest,
		)
		return
	}

	todo.Title = updatedTodo.Title
	todo.Completed = updatedTodo.Completed
	todoCache[id] = todo
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(todo)
}

func deleteTodoHandler(w http.ResponseWriter, req *http.Request) {
	id, err := strconv.Atoi(req.PathValue("id"))
	if err != nil {
		http.Error(
			w,
			"Invalid ID",
			http.StatusBadRequest,
		)
		return
	}
	_, ok := todoCache[id]
	if !ok {
		http.Error(
			w,
			"Todo not found",
			http.StatusNotFound,
		)
		return
	}

	mu.Lock()
	delete(todoCache, id)
	mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}