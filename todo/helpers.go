package todo

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed *bool     `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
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
