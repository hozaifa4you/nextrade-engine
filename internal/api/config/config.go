package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	AppEnv      string `default:"development"`
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: mustEnv("DATABASE_URL"),
		JWTSecret:   mustEnv("JWT_SECRET"),
		AppEnv:      getEnv("APP_ENV", "development"),
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return os.Getenv(key)
	}

	return defaultValue
}

func mustEnv(key string) string {
	if val := os.Getenv(key); val != "" {
		return os.Getenv(key)
	}

	panic("Environment variable " + key + " is required but not set")
}
