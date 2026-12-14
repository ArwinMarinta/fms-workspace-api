package quick_access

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

	quickAccessRoutes := router.Group("/quick-access")
	{
		quickAccessRoutes.GET("", controller.FindAll)

		quickAccessRoutes.GET("/:id", controller.FindByID)

		quickAccessRoutes.POST("", controller.Create)

		quickAccessRoutes.PUT("/:id", controller.Update)

		quickAccessRoutes.PATCH("/:id/favorite", controller.UpdateFavorite)

		quickAccessRoutes.DELETE("/:id", controller.Delete)
	}
}
