package config

import (
	"log"
	"os"
)

type config struct {
	AppPort string

    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
    DBSSLMode  string
}

func loadConfig() *config {
	if err := os.Setenv("APP_PORT", "8080"); err != nil {
		log.Fatalf("Error setting APP_PORT: %v", err)
	}
	return &config{
		AppPort: os.Getenv("APP_PORT"),

		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSL_MODE"),
	}
}
	
