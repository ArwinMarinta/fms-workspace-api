package routes

import (
	"net/http"
	"time"

	"fms-workspace-api/application/configs"
	"fms-workspace-api/application/features/auth"
	"fms-workspace-api/application/features/documents"
	"fms-workspace-api/application/features/health"
	"fms-workspace-api/application/features/quick_access"
	"fms-workspace-api/application/features/releases-ticket/release"
	"fms-workspace-api/application/features/storage/weekly_storage"
	"fms-workspace-api/application/helpers"
	"fms-workspace-api/application/middleware"
	"fms-workspace-api/application/features/feature_historical"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(
	config *configs.Config,
	db *gorm.DB,
) (*gin.Engine, error) {

	// Gin Mode
	if config.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			config.FrontendURL,
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
			"Accept",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Root Endpoint
	router.GET("/", func(c *gin.Context) {
		helpers.SuccessResponse(
			c,
			http.StatusOK,
			"Welcome to FMS Workspace API",
			gin.H{
				"application": config.AppName,
				"version":     config.AppVersion,
				"environment": config.AppEnv,
			},
		)
	})

	// API Version
	api := router.Group("/api/v1")

	// JWT Manager
	jwtManager, err := helpers.NewJWTManager(
		config.JWTSecret,
		config.JWTExpiration,
	)

	if err != nil {
		return nil, err
	}

	// ========================================
	// Public Routes
	// ========================================

	health.RegisterRoutes(api, config)

	if err := auth.RegisterRoutes(
		api,
		db,
		jwtManager,
		config.AuthRegisterEnabled,
	); err != nil {
		return nil, err
	}

	// ========================================
	// Protected Routes
	// ========================================

	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(jwtManager))

	// Register Modules
	release.RegisterRoutes(protected, db)
	weekly_storage.RegisterRoutes(protected, db)
	quick_access.RegisterRoutes(protected, db)
	documents.RegisterRoutes(protected, db)
	feature_historical.RegisterRoutes(protected, db)

	// ========================================
	// Route Not Found
	// ========================================

	router.NoRoute(func(c *gin.Context) {
		helpers.ErrorResponse(
			c,
			http.StatusNotFound,
			"Route does not exist",
			nil,
		)
	})

	return router, nil
}
