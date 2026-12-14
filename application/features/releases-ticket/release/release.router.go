package release

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	db *gorm.DB,
) {
	service := NewService(db)
	controller := NewController(service)

	releaseRoutes := router.Group("/releases")
	{
		releaseRoutes.GET("", controller.FindAll)

		releaseRoutes.GET("/:id", controller.FindByID)

		releaseRoutes.POST("", controller.Create)

		releaseRoutes.PUT("/:id", controller.Update)

		releaseRoutes.DELETE("/:id", controller.Delete)
	}
}
