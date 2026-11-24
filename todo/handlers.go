package todo

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func PoolHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func (h *Handler) CheckDBHealth(w http.ResponseWriter, req *http.Request) {
	pingCtx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	if err := h.db.Ping(pingCtx); err != nil {
		log.Printf("Cannot ping database, %v", err)
		WriteJsonError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	WriteJsonResponse(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) CreateTodoHandler(w http.ResponseWriter, req *http.Request) {
	// Declare a variable of type Todo to hold the incoming JSON data from the request body.
	var todo Todo
	// Use json.NewDecoder to read the request body and decode the JSON into the todo variable. If there's an error during decoding, respond with a 400 Bad Request status and an error message.
	err := json.NewDecoder(req.Body).Decode(&todo)
	if err != nil {
		log.Printf("Invalid JSON, %v", err)
		WriteJsonError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Check if the Title field of the todo is empty. If it is, respond with a 400 Bad Request status and an error message indicating that the title is required.
	if todo.Title == "" {
		WriteJsonError(w, http.StatusBadRequest, "Title is required")
		return
	}

	// h.db.Exec(req.Context(), "INSERT INTO todos (title, completed) VALUES ()")
	err = h.db.QueryRow(req.Context(),
		`INSERT INTO todos (title, completed)
		VALUES ($1, COALESCE($2, FALSE))
		RETURNING id, title, completed, created_at`,
		todo.Title, todo.Completed,
	).Scan(&todo.ID, &todo.Title, &todo.Completed, &todo.CreatedAt)
	if err != nil {
		log.Printf("Failed to insert new element %v", err)
		WriteJsonError(w, http.StatusInternalServerError, "Failed to insert new element")
		return
	}
	WriteJsonResponse(w, http.StatusCreated, todo)
}

func (h *Handler) GetAllTodosHandler(w http.ResponseWriter, req *http.Request) {
	todos := []Todo{}
	rows, err := h.db.Query(req.Context(),
		`SELECT id, title, completed, created_at FROM todos ORDER BY id`,
	)
	if err != nil {
		log.Printf("Failed to get data from table 'GetAllTodosHandler' %v", err)
		WriteJsonError(w, http.StatusInternalServerError, "Failed to get data from table")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var t Todo
		err := rows.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
		if err != nil {
			log.Printf("Failed to read a todo from table %v", err)
			WriteJsonError(w, http.StatusInternalServerError, "Failed to read a todo from table")
			return
		}
		todos = append(todos, t)
	}
	if err := rows.Err(); err != nil {
		log.Printf("An error during iterating through the todos %v", err)
		WriteJsonError(w, http.StatusInternalServerError, "Failed to read todos")
		return
	}
	// Use the WriteJsonResponse helper function to send the todos slice as a JSON response with a 200 OK status code.
	WriteJsonResponse(w, http.StatusOK, todos)
}

func (h *Handler) GetTodoByIdHandler(w http.ResponseWriter, req *http.Request) {
	// Extract the ID from the URL path.
	id, err := strconv.Atoi(req.PathValue("id"))
	// If the ID is not a valid integer, respond with a 400 Bad Request status and an error message indicating that the ID is invalid.
	if err != nil {
		WriteJsonError(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	var todo Todo
	err = h.db.QueryRow(req.Context(),
		`SELECT id, title, completed, created_at FROM todos WHERE id = $1`,
		id,
	).Scan(&todo.ID, &todo.Title, &todo.Completed, &todo.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		log.Printf("No rows with ID, %v", err)
		WriteJsonError(w, http.StatusNotFound, "ID not found")
		return
	}
	if err != nil {
		log.Printf("Something went wrong while getting todo with ID, %v", err)
		WriteJsonError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	WriteJsonResponse(w, http.StatusOK, todo)
}

func UpdateTodoHandler(w http.ResponseWriter, req *http.Request) {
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

func DeleteTodoHandler(w http.ResponseWriter, req *http.Request) {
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
