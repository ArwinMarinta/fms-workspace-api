package health

import (
	"fms-workspace-api/application/configs"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	config *configs.Config,
) {
	service := NewService(config)
	controller := NewController(service)

	healthRoutes := router.Group("/health")
	{
		healthRoutes.GET("", controller.Check)
	}
}
