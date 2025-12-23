package main

import (
	"github.com/Alvarocar/stocks_api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Register routes
	registerRoutes(r)

	r.Run() // Start the server
}

func registerRoutes(r *gin.Engine) {
	routes.RegisterRoutes(r)
}
