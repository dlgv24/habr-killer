package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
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
	if databaseURL == "" {
		return nil, errors.New("AUTH_DATABASE_URL is required")
	}
	secret := os.Getenv("AUTH_JWT_SECRET")
	if len(secret) < 32 {
		return nil, errors.New("AUTH_JWT_SECRET must contain at least 32 bytes")
	}

	return &AuthConfig{
		Port:        port,
		DatabaseURL: databaseURL,
		JWTSecret:   []byte(secret),
	}, nil
}

func LoadArticleConfig() (*ArticleConfig, error) {
	port := os.Getenv("ARTICLE_PORT")
	if port == "" {
		port = "8081"
	}
	if err := CheckPort(port); err != nil {
		return nil, fmt.Errorf("ARTICLE_PORT: %w", err)
	}
	dsn := os.Getenv("ARTICLE_DATABASE_URL")
	if dsn == "" {
		return nil, errors.New("ARTICLE_DATABASE_URL is required")
	}
	base := os.Getenv("AUTH_SERVICE_URL")
	if base == "" {
		base = "http://127.0.0.1:8080"
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, errors.New("invalid AUTH_SERVICE_URL")
	}
	return &ArticleConfig{Port: port, DatabaseURL: dsn, AuthServiceURL: strings.TrimRight(base, "/")}, nil
}
