package router

import (
	"net/http"

	"github.com/agnos-backend/internal/handler"
	"github.com/agnos-backend/internal/middleware"
	"github.com/agnos-backend/internal/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	_ "github.com/agnos-backend/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Setup(
	staffHandler *handler.StaffHandler,
	patientHandler *handler.PatientHandler,
	jwtSecret string,
	logger *zap.Logger,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()

	r.Use(middleware.RequestIDMiddleware())
	r.Use(middleware.RecoveryMiddleware(logger))
	r.Use(middleware.LoggingMiddleware(logger))
	r.Use(middleware.RateLimitMiddleware(100))

	r.GET("/health", func(c *gin.Context) {
		utils.SuccessResponse(c, http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	staff := r.Group("/staff")
	{
		staff.POST("/create", staffHandler.CreateStaff)
		staff.POST("/login", staffHandler.Login)
	}

	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware(jwtSecret))
	{
		patient := protected.Group("/patient")
		{
			patient.POST("/search", patientHandler.SearchPatients)
		}
	}

	return r
}
