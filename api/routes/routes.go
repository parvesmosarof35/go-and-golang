package routes

import (
	"net/http"

	"note-app/internal/auth"
	"note-app/internal/middleware"
	"note-app/internal/note"
	"note-app/internal/user"
	"note-app/pkg/utils"
)

func Setup() *http.ServeMux {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "docs/api.json")
	})

	// Debug endpoint to test token
	mux.HandleFunc("/debug/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.SendError(w, http.StatusUnauthorized, "No authorization header")
			return
		}

		utils.SendSuccess(w, http.StatusOK, map[string]interface{}{
			"authHeader": authHeader,
			"message":    "Debug info received",
		}, "Token debug info")
	})

	// Authentication routes
	mux.HandleFunc("/auth/register", auth.Register)
	mux.HandleFunc("/auth/login", auth.Login)
	mux.HandleFunc("/auth/verify", auth.Verify)
	mux.HandleFunc("/auth/refresh", auth.RefreshToken)

	// User routes (protected)
	mux.HandleFunc("/user/profile", middleware.Auth(user.GetProfile))
	mux.HandleFunc("/user/upload-avatar", middleware.Auth(user.UploadAvatar))

	// Note routes
	mux.HandleFunc("/notes", note.GetNotes)                           // Public - get all notes
	mux.HandleFunc("/notes/", note.HandleNote)                        // Handle specific note operations
	mux.HandleFunc("/notes/create", middleware.Auth(note.CreateNote)) // Protected - create note

	return mux
}
