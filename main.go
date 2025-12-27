// main.go
package main

import (
	"context"
	"log"

	"stocks_api/db"
	"stocks_api/setup"
	"stocks_api/stocks"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()

	config, err := setup.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	gin.SetMode(config.GinMode)

	pool, err := setup.NewDBPool(ctx, config.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("Successfully connected to database")

	queries := db.New(pool)

	r := gin.Default()

	setup.SetupCORS(r, config.AllowOrigins)

	setup.SetupRoutes(r,
		stocks.NewStockRoutes(pool, queries),
	)
	// Start server
	log.Printf("Starting server on port %s", config.Port)
	if err := r.Run(":" + config.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
