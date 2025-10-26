package routes

import (
	"go_basic/controllers"

	"github.com/gin-gonic/gin"
)

func HealthCheckRoutes(y *gin.Engine) {
	health := y.Group("/health-check")
	{
		health.GET("/", controllers.HealthCheck)

	}
}
