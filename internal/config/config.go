package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	NodeApiHost  string
	NodeApiToken string
	ServerPort   string
}

func Load() (*Config, error) {
	if err := godotenv.Load(".env"); err != nil {
		return nil, fmt.Errorf("Error loading file: %v", err)
	}

	return &Config{
		NodeApiHost:  getEnv("NODE_API_HOST", "http://127.0.0.1:8080"),
		NodeApiToken: getEnv("NODE_API_Token", "test_token"),
		ServerPort:   getEnv("SERVER_PORT", "8080"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return defaultValue
}
