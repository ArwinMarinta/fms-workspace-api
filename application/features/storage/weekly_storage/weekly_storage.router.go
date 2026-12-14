package weekly_storage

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

	storageRoutes := router.Group("/weekly-storages")
	{
		storageRoutes.GET("", controller.FindAll)

		storageRoutes.GET("/latest", controller.FindLatest)

		storageRoutes.GET("/trends", controller.FindTrends)

		storageRoutes.GET("/:id", controller.FindByID)

		storageRoutes.POST("", controller.Create)

		storageRoutes.PUT("/:id", controller.Update)

		storageRoutes.DELETE("/:id", controller.Delete)
	}
}
