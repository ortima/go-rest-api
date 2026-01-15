package config

import (
	"errors"
	"log"
	"os"
)

type Config struct {
	DatabaseUrl string
	ServerPort  string
}

func LoadConfig() (*Config, error) {
	dbUrl, ok := os.LookupEnv("DATABASE_URL")

	if !ok {
		return nil, errors.New("DATABASE_URL environment variable not set")
	}

	serverPort := getEnv("SERVER_PORT", "8080")

	return &Config{
		DatabaseUrl: dbUrl,
		ServerPort:  serverPort,
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	log.Printf("env %s not set, using default", key)
	return defaultValue
}
