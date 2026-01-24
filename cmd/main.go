package main

import (
	"context"
	"diro-pilates-api/internal/models"
	"diro-pilates-api/internal/routes"
	"diro-pilates-api/internal/seeders"
	"diro-pilates-api/pkg/database"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Connect to the database
	database.ConnectDB()

	// Run database migrations
	err := database.DB.AutoMigrate(&models.Court{}, &models.CourtSlot{}, &models.Reservation{})
	if err != nil {
		log.Fatal("failed to run database migration:", err)
	}

	log.Println("database migration completed successfully")

	// Seed dummy data for Courts if none exist
	seeders.LoadSeeders()

	// Set up HTTP routes using chi router
	router := routes.InitAPIRoutes()

	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create HTTP server
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Channel to listen for shutdown signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		log.Printf("server is running on port %s.\n", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("failed to start the server:", err)
		}
	}()

	// Wait for shutdown signal
	<-quit
	log.Println("shutting down server...")

	// Create context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("server forced to shutdown:", err)
	}

	// Close database connection
	sqlDB, err := database.DB.DB()
	if err == nil {
		sqlDB.Close()
		log.Println("database connection closed")
	}

	log.Println("server exited gracefully")
}
