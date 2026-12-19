package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort  string
	JWTSecret   string
	JWTExpiry   time.Duration
	BaseURL     string
	CORSOrigins string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	expiryHours, _ := strconv.Atoi(os.Getenv("JWT_EXPIRY_HOURS"))
	if expiryHours == 0 {
		expiryHours = 24
	}

	cors := os.Getenv("CORS_ORIGINS")
	if cors == "" {
		cors = "*"
	}

	return &Config{
		ServerPort:  port,
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTExpiry:   time.Duration(expiryHours) * time.Hour,
		BaseURL:     os.Getenv("BASE_URL"),
		CORSOrigins: cors,
	}, nil
}
