package routes

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	// Define API routes here
	v1 := r.Group("/v1")
	{
		v1.GET("/stocks", getStocks)
		v1.GET("/stocks/filters", getFilters)
	}
}

func getStocks(c *gin.Context) {
	// Placeholder for /v1/stocks endpoint
	c.JSON(200, gin.H{"message": "Stocks endpoint"})
}

func getFilters(c *gin.Context) {
	// Placeholder for /v1/stocks/filters endpoint
	c.JSON(200, gin.H{"message": "Filters endpoint"})
}
