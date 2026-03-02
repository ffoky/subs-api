package config

import (
	"fmt"
	"os"
)

const (
	defaultHTTPPort = "8080"
	defaultDBHost   = "localhost"
	defaultDBPort   = "5432"
	defaultDBUser   = "postgres"
	defaultDBPass   = "postgres"
	defaultDBName   = "subscriptions"
)

type Config struct {
	HTTPPort string
	DBHost   string
	DBPort   string
	DBUser   string
	DBPass   string
	DBName   string
}

func Load() (*Config, error) {
	cfg := &Config{
		HTTPPort: getEnv("HTTP_PORT", defaultHTTPPort),
		DBHost:   getEnv("DB_HOST", defaultDBHost),
		DBPort:   getEnv("DB_PORT", defaultDBPort),
		DBUser:   getEnv("DB_USER", defaultDBUser),
		DBPass:   getEnv("DB_PASSWORD", defaultDBPass),
		DBName:   getEnv("DB_NAME", defaultDBName),
	}

	if cfg.DBPass == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required")
	}

	return cfg, nil
}

func (c *Config) GetConnString() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
