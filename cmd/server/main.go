package main

import (
	"fmt"
	"log"
	"net/http"

	"note-app/api/routes"
	"note-app/internal/auth"
	"note-app/internal/config"
	"note-app/internal/database"
	"note-app/internal/middleware"
	"note-app/pkg/utils"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize database
	if err := database.Init(cfg.DatabaseURL); err != nil {
		log.Fatal("Database initialization failed:", err)
	}
	defer database.Close()

	// Initialize auth components
	auth.Init(cfg.JWTAccessSecret, cfg.JWTRefreshSecret, cfg.ExpiresIn, cfg.RefreshExpiresIn, cfg.BcryptSaltRounds)

	// Initialize Cloudinary service
	if err := utils.InitCloudinarySimpleAPI(); err != nil {
		log.Printf("Warning: Cloudinary initialization failed: %v", err)
		log.Println("Avatar upload will use placeholder URLs")
	}

	// Create JWT manager for middleware
	jwtManager := auth.GetJWTManager()
	middleware.SetJWTManager(jwtManager)

	// Setup routes
	router := routes.Setup()

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	fmt.Printf("Server starting on %s...\n", addr)
	log.Fatal(http.ListenAndServe(addr, router))
}
