package config

import (
	"errors"
	"os"
)

type Config struct {
	DatabaseURL string
}

func Load() (Config, error) {
	url := os.Getenv("POSTGRES_URL") // Load environment variables from .env file if it exists
	if url == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}

	return Config{DatabaseURL: url}, nil
}
