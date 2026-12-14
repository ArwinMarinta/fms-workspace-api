package documents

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

	documentationRoutes := router.Group("/documentations")
	{
		documentationRoutes.GET("", controller.FindAll)

		documentationRoutes.GET("/:id", controller.FindByID)

		documentationRoutes.POST("", controller.Create)

		documentationRoutes.PUT("/:id", controller.Update)

		documentationRoutes.PATCH("/:id/favorite", controller.UpdateFavorite)

		documentationRoutes.DELETE("/:id", controller.Delete)
	}
}
