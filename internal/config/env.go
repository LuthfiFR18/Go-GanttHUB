package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	ERPBaseURL   string
	ERPAPIKey    string
	ERPAPISecret string

	JWTSecret string
}

var AppConfig Config

func Load() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env not found, using system environment")
	}

	AppConfig = Config{
		AppPort: getEnv("APP_PORT", "8080"),

		DBHost: getEnv("DB_HOST", "localhost"),
		DBPort: getEnv("DB_PORT", "5432"),
		DBUser: getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName: getEnv("DB_NAME", "go_gantt_hub"),

		ERPBaseURL:   getEnv("ERPNEXT_BASE_URL", ""),
		ERPAPIKey:    getEnv("ERPNEXT_API_KEY", ""),
		ERPAPISecret: getEnv("ERPNEXT_API_SECRET", ""),

		JWTSecret: getEnv("JWT_SECRET", "secret"),
	}
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}