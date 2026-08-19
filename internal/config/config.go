package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL   string
	Port          string
	YouTubeAPIKey string
}

func Load() (*Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	return &Config{
		DatabaseURL:   databaseURL,
		Port:          port,
		YouTubeAPIKey: os.Getenv("YOUTUBE_API_KEY"),
	}, nil
}
