package main

import (
	"diro-pilates-api/internal/models"
	"diro-pilates-api/internal/routes"
	"diro-pilates-api/internal/seeders"
	"diro-pilates-api/pkg/database"
	"log"
	"net/http"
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

	// Set up HTTP routes and start the server
	routes.InitAPIRoutes()

	// Start the HTTP server
	log.Println("server is running on port 8080.")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("failed to start the server:", err)
	}
}
