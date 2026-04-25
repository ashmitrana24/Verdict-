package main

import (
	"fmt"
	"log"

	"github.com/verdict/backend/internal/config"
	"github.com/verdict/backend/internal/database"
	"github.com/verdict/backend/internal/handlers"
	"github.com/verdict/backend/internal/router"
	"github.com/verdict/backend/internal/services"
)

func main() {
	// Load config
	cfg := config.Load()

	// Connect to database
	database.Connect(cfg.DatabaseURL)

	// Seed data
	database.SeedTopics()
	database.SeedProblems()

	// Initialize Codeforces client
	cfClient := services.NewCodeforcesClient(cfg.CFAPIBase)

	// Initialize handlers
	h := handlers.NewHandler(cfClient)

	// Setup router
	r := router.Setup(h, cfg.FrontendURL)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("🚀 Verdict API server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
