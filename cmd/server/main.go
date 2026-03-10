package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/agnos-backend/internal/client"
	"github.com/agnos-backend/internal/config"
	"github.com/agnos-backend/internal/database"
	"github.com/agnos-backend/internal/handler"
	"github.com/agnos-backend/internal/repository"
	"github.com/agnos-backend/internal/router"
	"github.com/agnos-backend/internal/service"
	"go.uber.org/zap"
)

// @title           Agnos Hospital Middleware API
// @version         1.0
// @description     A hospital middleware API that enables staff to search and manage patient records across hospital systems.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@agnos.io

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your JWT token with the "Bearer " prefix, e.g. "Bearer eyJhbGci..."

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	logger.Info("Starting Agnos Hospital Middleware API")

	cfg := config.Load(logger)

	db, err := database.NewPostgresDB(cfg, logger)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	staffRepo := repository.NewStaffRepository(db)
	patientRepo := repository.NewPatientRepository(db)

	hospitalClient := client.NewHospitalClient(cfg.HospitalAPIURL, logger)

	staffService := service.NewStaffService(staffRepo, cfg, logger)
	patientService := service.NewPatientService(patientRepo, hospitalClient, logger)

	staffHandler := handler.NewStaffHandler(staffService, logger)
	patientHandler := handler.NewPatientHandler(patientService, logger)

	r := router.Setup(staffHandler, patientHandler, cfg.JWTSecret, logger)

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("Server starting", zap.String("port", cfg.ServerPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited gracefully")
}
