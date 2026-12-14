package feature_historical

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

	featureHistoricalRoutes := router.Group("/feature-historicals")

	{
		featureHistoricalRoutes.GET("", controller.FindAll)

		featureHistoricalRoutes.GET("/:id", controller.FindByID)

		featureHistoricalRoutes.POST("", controller.Create)

		featureHistoricalRoutes.PATCH("/:id", controller.Update)

		featureHistoricalRoutes.GET("/:id/revisions", controller.FindRevisions)

		featureHistoricalRoutes.GET("/:id/revisions/:version", controller.FindRevisionByVersion)

		featureHistoricalRoutes.POST("/:id/revisions", controller.CreateRevision)
	}
}
