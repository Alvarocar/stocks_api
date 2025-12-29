package stocks

import (
	"net/http"
	"strings"

	"stocks_api/db"
	"stocks_api/stocks/dtos"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StockRoutes struct {
	stockService *StockService
}

func NewStockRoutes(pool *pgxpool.Pool, queries *db.Queries) *StockRoutes {
	return &StockRoutes{
		stockService: NewStockService(queries),
	}
}

func (rt *StockRoutes) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/v1")
	{
		v1.GET("/stocks", rt.getStocks)
		v1.GET("/stocks/:ticker", rt.getStockDetail)
		v1.GET("/stocks/filters", rt.getFilters)
		v1.GET("/stocks/recommendations", rt.GetStockRecommendation)
	}
}

func (rt *StockRoutes) getStocks(c *gin.Context) {
	var filters dtos.StockFilters
	if err := c.ShouldBindQuery(&filters); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := rt.stockService.GetStocks(c.Request.Context(), filters)
	if err != nil {
		c.JSON(err.StatusCode(), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (rt *StockRoutes) getFilters(c *gin.Context) {
	result, err := rt.stockService.GetFilters(c.Request.Context())
	if err != nil {
		c.JSON(err.StatusCode(), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (rt *StockRoutes) getStockDetail(c *gin.Context) {
	ticker := strings.ToUpper(c.Param("ticker"))
	result, err := rt.stockService.GetStockDetail(c.Request.Context(), ticker)
	if err != nil {
		c.JSON(err.StatusCode(), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (rt *StockRoutes) GetStockRecommendation(c *gin.Context) {
	limit := 10
	result, err := rt.stockService.GetStockRecommendations(c.Request.Context(), limit)
	if err != nil {
		c.JSON(err.StatusCode(), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
