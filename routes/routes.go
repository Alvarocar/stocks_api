package routes

import (
	"net/http"

	"stocks_api/dtos"
	"stocks_api/services"

	"github.com/gin-gonic/gin"
)

type Routes struct {
	stockService *services.StockService
}

func NewRoutes(stockService *services.StockService) *Routes {
	return &Routes{stockService: stockService}
}

func (rt *Routes) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/v1")
	{
		v1.GET("/stocks", rt.getStocks)
		v1.GET("/stocks/filters", rt.getFilters)
	}
}

func (rt *Routes) getStocks(c *gin.Context) {
	var filters dtos.StockFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := rt.stockService.GetStocks(c.Request.Context(), filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (rt *Routes) getFilters(c *gin.Context) {
	result, err := rt.stockService.GetFilters(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
