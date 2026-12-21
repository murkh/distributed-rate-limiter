package main

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	RedisAddr string
	Algorithm string
}

func LoadConfig() Config {
	_ = godotenv.Load() // optional .env; real env vars take precedence
	return Config{
		RedisAddr: envOr("REDIS_ADDR", "localhost:6379"),
		Algorithm: os.Getenv("ALGORITHM"),
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
