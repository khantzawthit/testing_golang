package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT string
	DSN  string
}

func LoadConfig() *Config {
	// Load .env file (ignore error in production if using real OS env vars)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, falling back to system environment variables")
	}

	return &Config{
		PORT: getEnv("PORT", "8080"),
		DSN:  getEnv("DSN", "postgres://abed:admin@localhost:5432/blog_db?sslmode=disable"),
	}
}

func getEnv(name string, defaultValue string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return defaultValue
}
