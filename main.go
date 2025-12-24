// main.go
package main

import (
	"context"
	"log"

	"stocks_api/db"
	"stocks_api/routes"
	"stocks_api/services"
	"stocks_api/shared"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()

	// Load configuration
	config, err := shared.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode
	gin.SetMode(config.GinMode)

	// Initialize database connection pool
	pool, err := shared.NewDBPool(ctx, config.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("Successfully connected to database")

	// Initialize queries
	queries := db.New(pool)

	// Initialize services
	stockService := services.NewStockService(queries)

	// Initialize Gin router
	r := gin.Default()

	// Register routes
	routesHandler := routes.NewRoutes(stockService)
	routesHandler.RegisterRoutes(r)

	// Start server
	log.Printf("Starting server on port %s", config.Port)
	if err := r.Run(":" + config.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
