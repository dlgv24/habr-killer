package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func CheckPort(port string) error {
	if port == "" {
		return EmptyPort
	}
	_, err := strconv.Atoi(port)
	if err != nil {
		return InvalidPort
	}
	return nil
}

func LoadAuthConfig() (*AuthConfig, error) {
	port := os.Getenv("AUTH_PORT")
	err := CheckPort(port)
	if errors.Is(err, EmptyPort) {
		port = "8080"
	} else if err != nil {
		return nil, fmt.Errorf("AUTH_PORT: %w", err)
	}

	databaseURL := os.Getenv("AUTH_DATABASE_URL")

	return &AuthConfig{
		Port: port,
		DatabaseURL: databaseURL,
	}, nil
}

