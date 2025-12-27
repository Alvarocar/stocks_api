package setup

import (
	"github.com/gin-gonic/gin"
)

type Route interface {
	RegisterRoutes(r *gin.Engine)
}

func SetupRoutes(r *gin.Engine, routes ...Route) {
	for _, route := range routes {
		route.RegisterRoutes(r)
	}
}
