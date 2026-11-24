package main

import (
	"log"
	"net/http"

	"github.com/ibrahim-baatiah/go-todo/config"
	"github.com/ibrahim-baatiah/go-todo/store"
	"github.com/ibrahim-baatiah/go-todo/todo"
)

func main() {
	// Create a mux router, it handles routing of requests to the appropriate handler functions.
	mux := http.NewServeMux()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := store.ConnectToDatabase(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	h := todo.PoolHandler(db)

	// HandleFunc takes a pattern and a handler function. The pattern is the URL path, and the handler function is called when a request matches that pattern.
	mux.HandleFunc("GET /{$}", helloHandler)
	mux.HandleFunc("POST /todos", h.CreateTodoHandler)
	mux.HandleFunc("GET /todos", h.GetAllTodosHandler)
	mux.HandleFunc("GET /healthz", h.CheckDBHealth)
	mux.HandleFunc("GET /todos/{id}", h.GetTodoByIdHandler)
	mux.HandleFunc("PUT /todos/{id}", todo.UpdateTodoHandler)
	mux.HandleFunc("DELETE /todos/{id}", todo.DeleteTodoHandler)

	// Start the HTTP server on port 3000 and use the mux router to handle incoming requests.
	log.Println("Starting server on :3000")
	log.Fatal(http.ListenAndServe(":3000", mux))
}

func helloHandler(w http.ResponseWriter, req *http.Request) {
	todo.WriteJsonResponse(w, http.StatusOK, map[string]string{
		"message": "Hello, World!",
	})
}
