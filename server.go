package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Initialize database connection
	if err := InitDatabase(); err != nil {
		log.Fatal("Database initialization failed:", err)
	}
	defer CloseDatabase()

	// Setup routes
	SetupRoutes()

	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
