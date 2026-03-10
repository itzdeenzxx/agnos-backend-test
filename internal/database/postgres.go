package database

import (
	"fmt"

	"github.com/agnos-backend/internal/config"
	"github.com/agnos-backend/internal/models"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewPostgresDB(cfg *config.Config, zapLogger *zap.Logger) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	zapLogger.Info("Connected to PostgreSQL",
		zap.String("host", cfg.DBHost),
		zap.String("database", cfg.DBName),
	)

	if err := runMigrations(db, zapLogger); err != nil {
		return nil, err
	}

	return db, nil
}

func runMigrations(db *gorm.DB, zapLogger *zap.Logger) error {
	zapLogger.Info("Running database migrations")

	if err := db.AutoMigrate(&models.Staff{}, &models.Patient{}); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	zapLogger.Info("Database migrations completed")
	return nil
}
