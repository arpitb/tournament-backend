package config

import (
	"os"
)

// Config holds runtime configuration for the service.
type Config struct {
	Addr  string
	DBURL string
}

func Load() Config {
	addr := getenv("APP_ADDR", ":8080")
	dbURL := getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/tournament?sslmode=disable")

	return Config{
		Addr:  addr,
		DBURL: dbURL,
	}
}

func getenv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
