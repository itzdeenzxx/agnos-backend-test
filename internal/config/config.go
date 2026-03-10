package config

import (
	"os"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

type Config struct {
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	JWTSecret      string
	HospitalAPIURL string
	ServerPort     string
}

func Load(logger *zap.Logger) *Config {
	if err := godotenv.Load(); err != nil {
		logger.Warn("No .env file found, reading from environment")
	}

	cfg := &Config{
		DBHost:         getEnv("DB_HOST", "postgres"),
		DBPort:         getEnv("DB_PORT", "5432"),
		DBUser:         getEnv("DB_USER", "agnos"),
		DBPassword:     getEnv("DB_PASSWORD", "agnos_secret"),
		DBName:         getEnv("DB_NAME", "agnos_db"),
		JWTSecret:      getEnv("JWT_SECRET", "change-me-in-production"),
		HospitalAPIURL: getEnv("HOSPITAL_API_URL", "https://hospital-a.api.co.th"),
		ServerPort:     getEnv("SERVER_PORT", "8080"),
	}

	logger.Info("Configuration loaded successfully")
	return cfg
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
