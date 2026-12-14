package main

import (
	"fmt"
	"log"
	"time"

	"fms-workspace-api/application/configs"
	"fms-workspace-api/application/routes"
)

func main() {
	// Load Environment
	config := configs.LoadEnv()

	// Database Connection & Auto Migration
	db, err := configs.ConnectDatabase(config)

	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	sqlDB, err := db.DB()

	if err != nil {
		log.Fatalf("Invalid database connection: %v", err)
	}

	defer sqlDB.Close()

	// Setup Router
	router, err := routes.SetupRouter(config, db)

	if err != nil {
		log.Fatalf("Router initialization failed: %v", err)
	}

	// Application Information
	printApplicationInfo(config)

	// Start Application
	if err := router.Run(":" + config.AppPort); err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}
}

func printApplicationInfo(config *configs.Config) {
	fmt.Println()
	fmt.Println("============================================")
	fmt.Println("          FMS WORKSPACE API")
	fmt.Println("============================================")

	fmt.Printf(" Application  : %s\n", config.AppName)
	fmt.Printf(" Version      : %s\n", config.AppVersion)
	fmt.Printf(" Environment  : %s\n", config.AppEnv)
	fmt.Printf(" Port         : %s\n", config.AppPort)
	fmt.Printf(" Database     : %s\n", config.DBName)
	fmt.Printf(" DB Status    : Connected\n")
	fmt.Printf(" Auto Migrate : %t\n", config.DBAutoMigrate)
	fmt.Printf(" Registration : %t\n", config.AuthRegisterEnabled)
	fmt.Printf(" Started At   : %s\n", time.Now().Format(time.DateTime))
	fmt.Printf(" Server URL   : http://localhost:%s\n", config.AppPort)
	fmt.Printf(" Health URL   : http://localhost:%s/api/v1/health\n", config.AppPort)

	fmt.Println("============================================")
	fmt.Println()
}
