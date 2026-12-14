package configs

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// Application
	AppName     string
	AppEnv      string
	AppPort     string
	AppVersion  string
	FrontendURL string

	// Database
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBSSLMode     string
	DBTimezone    string
	DBAutoMigrate bool

	// Authentication
	JWTSecret           string
	JWTExpiration       string
	AuthRegisterEnabled bool
}

func LoadEnv() *Config {
	_ = godotenv.Load()

	return &Config{
		// Application
		AppName:     getEnv("APP_NAME", "FMS Workspace API"),
		AppEnv:      getEnv("APP_ENV", "development"),
		AppPort:     getEnv("APP_PORT", "8080"),
		AppVersion:  getEnv("APP_VERSION", "1.0.0"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),

		// Database
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5433"),
		DBUser:     getEnv("DB_USER", ""),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "fms_workspace"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		DBTimezone: getEnv("DB_TIMEZONE", "UTC"),

		DBAutoMigrate: getEnv(
			"DB_AUTO_MIGRATE",
			"false",
		) == "true",

		// Authentication
		JWTSecret:     getEnv("JWT_SECRET", ""),
		JWTExpiration: getEnv("JWT_EXPIRATION", "24h"),

		AuthRegisterEnabled: getEnv(
			"AUTH_REGISTER_ENABLED",
			"false",
		) == "true",
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return fallback
}
