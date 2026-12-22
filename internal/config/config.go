package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort    string
	DBName     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBHost     string
}

func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Printf(".env file doesn't exist ")
	}
	return Config{
		AppPort:    getEnv("PORT", "7171"),
		DBName:     getEnv("DB_NAME", ""),
		DBPort:     getEnv("DB_PORT", ""),
		DBUser:     getEnv("DB_USER", ""),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBHost:     getEnv("DB_HOST", ""),
	}
}

func getEnv(key, fallBack string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallBack
}
