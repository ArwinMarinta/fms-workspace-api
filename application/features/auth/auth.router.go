package auth

import (
	users "fms-workspace-api/application/features/user"
	"fms-workspace-api/application/helpers"
	"fms-workspace-api/application/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(
	router *gin.RouterGroup,
	db *gorm.DB,
	jwtManager *helpers.JWTManager,
	registerEnabled bool,
) error {
	repository := users.NewRepository(db)
	service, err := NewService(repository, jwtManager, registerEnabled)

	if err != nil {
		return err
	}

	controller := NewController(service)

	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/register", controller.Register)

		authRoutes.POST("/login", controller.Login)
	}

	protected := authRoutes.Group("")
	protected.Use(middleware.AuthMiddleware(jwtManager))
	{
		protected.GET("/me", controller.Me)
	}

	return nil
}
