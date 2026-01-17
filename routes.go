package main

import "net/http"

func notesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		getNotes(w, r)
	case "POST":
		createNote(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func noteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		getNote(w, r)
	case "PUT":
		updateNote(w, r)
	case "DELETE":
		deleteNote(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// SetupRoutes configures all the HTTP routes
func SetupRoutes() {
	http.HandleFunc("/notes", notesHandler)
	http.HandleFunc("/notes/", noteHandler)
}
