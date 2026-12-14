package configs

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"time"

	"fms-workspace-api/application/features/documents"
	"fms-workspace-api/application/features/quick_access"
	"fms-workspace-api/application/features/releases-ticket/custodian_request"
	"fms-workspace-api/application/features/releases-ticket/digitech_review"
	"fms-workspace-api/application/features/releases-ticket/release_item"
	"fms-workspace-api/application/features/releases-ticket/release_repository"
	"fms-workspace-api/application/features/releases-ticket/ticket"
	"fms-workspace-api/application/features/storage/weekly_storage"
	"fms-workspace-api/application/features/storage/weekly_storage_item"
	"fms-workspace-api/application/features/user"
	"fms-workspace-api/application/features/feature_historical"
	"fms-workspace-api/application/features/feature_historical_revision"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectDatabase(config *Config) (*gorm.DB, error) {
	dsn := &url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			config.DBUser,
			config.DBPassword,
		),
		Host: net.JoinHostPort(
			config.DBHost,
			config.DBPort,
		),
		Path: "/" + config.DBName,
	}

	query := dsn.Query()

	query.Set("sslmode", config.DBSSLMode)
	query.Set("TimeZone", config.DBTimezone)

	dsn.RawQuery = query.Encode()

	db, err := gorm.Open(
		postgres.Open(dsn.String()),
		&gorm.Config{
			TranslateError: true,

			Logger: logger.Default.LogMode(
				logger.Warn,
			),
		},
	)

	if err != nil {
		return nil, fmt.Errorf(
			"failed to connect database: %w",
			err,
		)
	}

	sqlDB, err := db.DB()

	if err != nil {
		return nil, err
	}

	// Database Connection Pool
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(15 * time.Minute)

	// Validate Database Connection
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()

		return nil, fmt.Errorf(
			"database connection failed: %w",
			err,
		)
	}

	// Auto Migration
	if config.DBAutoMigrate {
		log.Println("[Database] Starting auto migration...")

		if err := db.AutoMigrate(
			&users.User{},

			// Release Monitoring
			&ticket.Ticket{},
			&release_item.ReleaseItem{},
			&custodian_request.CustodianRequest{},
			&digitech_review.DigitechReview{},
			&release_repository.ReleaseRepository{},

			// Infrastructure Monitoring
			&weekly_storage.WeeklyStorage{},
			&weekly_storage_item.WeeklyStorageItem{},

			&documents.Documentation{},
			&quick_access.QuickAccessTool{},

			//feature historical
			&feature_historical.FeatureHistorical{},
			&feature_historical_revision.FeatureHistoricalRevision{},
		); err != nil {
			_ = sqlDB.Close()

			return nil, fmt.Errorf(
				"database migration failed: %w",
				err,
			)
		}

		log.Println("[Database] Auto migration completed successfully")
	} else {
		log.Println("[Database] Auto migration disabled")
	}

	return db, nil
}
