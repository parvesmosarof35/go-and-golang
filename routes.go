package main

import (
	"encoding/json"
	"net/http"
)

func notesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		getNotes(w, r) // Public - anyone can view notes
	case "POST":
		authMiddleware(createNote)(w, r) // Protected - need authentication
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func noteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		getNote(w, r) // Public - anyone can view a specific note
	case "PUT":
		authMiddleware(updateNote)(w, r) // Protected - need authentication
	case "DELETE":
		authMiddleware(deleteNote)(w, r) // Protected - need authentication
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// SetupRoutes configures all the HTTP routes
func SetupRoutes() {
	// Authentication routes
	http.HandleFunc("/auth/register", register)
	http.HandleFunc("/auth/login", login)

	// Notes routes
	http.HandleFunc("/notes", notesHandler)
	http.HandleFunc("/notes/", noteHandler)

	// Health check route
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Note API is running",
			"version": "1.0.0",
		})
	})
}
