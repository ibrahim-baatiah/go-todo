package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ibrahim-baatiah/go-todo/config"
	"github.com/ibrahim-baatiah/go-todo/store"
	"github.com/ibrahim-baatiah/go-todo/todo"
)

func main() {

	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}

	shutdown, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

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
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	mux.HandleFunc("GET /todos/{id}", h.GetTodoByIdHandler)
	mux.HandleFunc("PUT /todos/{id}", h.UpdateTodoHandler)
	mux.HandleFunc("DELETE /todos/{id}", h.DeleteTodoHandler)

	srv := &http.Server{
		Addr:    ":3000",
		Handler: mux,
	}

	errCh := make(chan error, 1)
	go func() {
		// Start the HTTP server on port 3000 and use the mux router to handle incoming requests.
		log.Println("Starting server on :3000")
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		log.Printf("Stopped Listening %v", err)
		db.Close()
		os.Exit(1)
	case <-shutdown.Done():
		log.Printf("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Shutdown with error: %v", err)
			db.Close()
			os.Exit(1)
		}
		log.Printf("Shutdown complete.")
	}
}

func helloHandler(w http.ResponseWriter, req *http.Request) {
	todo.WriteJsonResponse(w, http.StatusOK, map[string]string{
		"message": "Hello, World!\nThis is for testing the AWS OIDC provider and GitHub Actions workflow for CI/CD pipeline.",
	})
}

func healthcheck() int {
	client := &http.Client{Timeout: 2 * time.Second}

	resp, err := client.Get("http://localhost:3000/healthz")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
