package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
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
	var dbReady atomic.Bool
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	h := todo.PoolHandler(db, &dbReady)

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		tableInitialized := false

		for {
			ctx, cancel := context.WithTimeout(shutdown, 5*time.Second)

			err := store.CheckConnectivity(ctx, db)

			if err == nil && !tableInitialized {
				err = store.CreateTables(ctx, db)

				if err == nil {
					tableInitialized = true
				}
			}

			cancel()

			if shutdown.Err() != nil {
				return
			}

			if err != nil {
				dbReady.Store(false)
				log.Printf("Database not ready: %v. Retrying in 5 seconds...", err)
			} else if !dbReady.Swap(true) {
				log.Println("Database ready; schema initialized")
			}

			select {
			case <-shutdown.Done():
				log.Println("Stopping database monitor")
				return
			case <-ticker.C:
			}
		}
	}()

	// HandleFunc takes a pattern and a handler function. The pattern is the URL path, and the handler function is called when a request matches that pattern.
	mux.HandleFunc("GET /{$}", helloHandler)
	mux.HandleFunc("POST /todos", h.CreateTodoHandler)
	mux.HandleFunc("GET /todos", h.GetAllTodosHandler)
	mux.HandleFunc("GET /healthz", h.CheckDBHealth)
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
		"message": "Hello, World!\nNow testing the traffic via Nginx proxy.",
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
