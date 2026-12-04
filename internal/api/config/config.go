package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	AppEnv        string
	DatabaseURL   string
	JWTSecret     string
	JWTTTLMinutes time.Duration
}

func Load() *Config {
	_ = godotenv.Load()

	jwtSecret := mustEnv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		panic("JWT_SECRET must be at least 32 characters long")
	}

	cfg := &Config{
		Port:          getEnv("APP_PORT", "8080"),
		AppEnv:        getEnv("APP_ENV", "development"),
		DatabaseURL:   mustEnv("DATABASE_URL"),
		JWTSecret:     jwtSecret,
		JWTTTLMinutes: time.Duration(getEnvInt("JWT_TTL_MINUTES", 60)) * time.Minute,
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return os.Getenv(key)
	}

	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		panic("Environment variable " + key + " must be a positive integer")
	}
	return number
}

func mustEnv(key string) string {
	if val := os.Getenv(key); val != "" {
		return os.Getenv(key)
	}

	panic("Environment variable " + key + " is required but not set")
}
