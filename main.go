package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed *bool  `json:"completed"`
}

var todoCache = make(map[int]Todo)
var nextID = 1

// Use a read-write mutex to synchronize access to the todoCache map. This allows multiple goroutines to read from the map concurrently, but only one goroutine can write to it at a time.
var mu = sync.RWMutex{}

func main() {
	// Create a mux router, it handles routing of requests to the appropriate handler functions.
	mux := http.NewServeMux()

	// HandleFunc takes a pattern and a handler function. The pattern is the URL path, and the handler function is called when a request matches that pattern.
	mux.HandleFunc("GET /{$}", helloHandler)
	mux.HandleFunc("POST /todos", createTodoHandler)
	mux.HandleFunc("GET /todos", getAllTodosHandler)
	mux.HandleFunc("GET /todos/{id}", getTodoByIdHandler)
	mux.HandleFunc("PUT /todos/{id}", updateTodoHandler)
	mux.HandleFunc("DELETE /todos/{id}", deleteTodoHandler)

	// Start the HTTP server on port 3000 and use the mux router to handle incoming requests.
	log.Println("Starting server on :3000")
	log.Fatal(http.ListenAndServe(":3000", mux))
}

// WriteJsonResponse is a helper function that writes a JSON response to the http.ResponseWriter. It sets the Content-Type header to application/json, writes the provided status code, and encodes the provided value as JSON. If there is an error during encoding, it logs the error.
func WriteJsonResponse(w http.ResponseWriter, statusCode int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if statusCode == http.StatusNoContent || statusCode == http.StatusNotModified || statusCode < 200 {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("WriteJSON: %v", err)
	}
}

// WriteJsonError is a helper function that writes a JSON error response to the http.ResponseWriter. It takes a status code and an error message, and uses the WriteJsonResponse function to send a JSON object containing the error and message.
func WriteJsonError(w http.ResponseWriter, status int, msg string) {
	WriteJsonResponse(w, status, map[string]string{
		"error":   http.StatusText(status),
		"message": msg,
	})
}

func helloHandler(w http.ResponseWriter, req *http.Request) {
	WriteJsonResponse(w, http.StatusOK, map[string]string{
		"message": "Hello, World!",
	})
}

func createTodoHandler(w http.ResponseWriter, req *http.Request) {
	// Declare a variable of type Todo to hold the incoming JSON data from the request body.
	var todo Todo
	// Use json.NewDecoder to read the request body and decode the JSON into the todo variable. If there's an error during decoding, respond with a 400 Bad Request status and an error message.
	err := json.NewDecoder(req.Body).Decode(&todo)
	if err != nil {
		WriteJsonError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Check if the Title field of the todo is empty. If it is, respond with a 400 Bad Request status and an error message indicating that the title is required.
	if todo.Title == "" {
		WriteJsonError(w, http.StatusBadRequest, "Title is required")
		return
	}

	mu.Lock()
	todo.ID = nextID
	nextID++
	completed := false
	todo.Completed = &completed
	todoCache[todo.ID] = todo
	mu.Unlock()

	WriteJsonResponse(w, http.StatusCreated, todo)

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
	// Use the WriteJsonResponse helper function to send the todos slice as a JSON response with a 200 OK status code.
	WriteJsonResponse(w, http.StatusOK, todos)

}

func getTodoByIdHandler(w http.ResponseWriter, req *http.Request) {
	// Extract the ID from the URL path.
	id, err := strconv.Atoi(req.PathValue("id"))
	// If the ID is not a valid integer, respond with a 400 Bad Request status and an error message indicating that the ID is invalid.
	if err != nil {
		WriteJsonError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	// Use a read lock to safely access the todoCache map and check if a todo with the given ID exists. If it does not exist, respond with a 404 Not Found status and an error message indicating that the todo was not found.
	mu.RLock()
	todo, ok := todoCache[id]
	mu.RUnlock()
	if !ok {
		WriteJsonError(w, http.StatusNotFound, "Todo not found")
		return
	}

	WriteJsonResponse(w, http.StatusOK, todo)
}

func updateTodoHandler(w http.ResponseWriter, req *http.Request) {
	// Extract the ID from the URL path.
	id, err := strconv.Atoi(req.PathValue("id"))
	if err != nil {
		WriteJsonError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	var updatedTodo Todo
	if err := json.NewDecoder(req.Body).Decode(&updatedTodo); err != nil {
		WriteJsonError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if updatedTodo.Title == "" || updatedTodo.Completed == nil {
		WriteJsonError(w, http.StatusBadRequest, "Title and Completed fields are required")
		return
	}

	mu.Lock()
	todo, ok := todoCache[id]
	if !ok {
		mu.Unlock()
		WriteJsonError(w, http.StatusNotFound, "Todo not found")
		return
	}
	todo.Title = updatedTodo.Title
	todo.Completed = updatedTodo.Completed
	todoCache[id] = todo
	mu.Unlock()

	WriteJsonResponse(w, http.StatusOK, todo)
}

func deleteTodoHandler(w http.ResponseWriter, req *http.Request) {
	id, err := strconv.Atoi(req.PathValue("id"))
	if err != nil {
		WriteJsonError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	mu.Lock()
	_, ok := todoCache[id]
	if !ok {
		mu.Unlock()
		WriteJsonError(w, http.StatusNotFound, "Todo not found")
		return
	}

	delete(todoCache, id)
	mu.Unlock()
	WriteJsonResponse(w, http.StatusNoContent, nil)
}
