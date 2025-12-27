package setup

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL  string
	Port         string
	GinMode      string
	AllowOrigins []string
}

func LoadConfig() (*Config, error) {
	// Cargar .env si existe (ignora error si no existe)
	_ = godotenv.Load()

	config := &Config{
		DatabaseURL:  getEnv("DATABASE_URL", "postgresql://postgres:postgres@localhost:5432/stocks?sslmode=disable"),
		Port:         getEnv("PORT", "8080"),
		GinMode:      getEnv("GIN_MODE", "debug"),
		AllowOrigins: strings.Split(getEnv("ALLOW_ORIGINS", "http://localhost:3000"), ","),
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
