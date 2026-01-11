package main

import (
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"
	"ecommerce-backend/internal/routes"
	"log"
)

func main() {
	// Connect to Database
	database.ConnectDB()

	// Auto Migrate Models
	// This will create the tables in the database if they don't exist
	err := database.DB.AutoMigrate(&models.User{}, &models.Product{}, &models.Order{}, &models.OrderItem{})
	if err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}
	log.Println("Database Migration Completed!")

	// Setup Router
	r := routes.SetupRouter()

	// Start Server
	log.Println("Server starting on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run server: ", err)
	}
}
