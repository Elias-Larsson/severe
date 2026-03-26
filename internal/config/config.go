package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB   PostgresConfig
	Port string
}

type PostgresConfig struct {
	Username string
	Password string
	URL      string
	Port     string
}

func LoadConfig() (*Config, error) {
	godotenv.Load("../../.env")

	cfg := &Config{
		DB: PostgresConfig{
			Username: os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PWD"),
			URL:      os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
		},
		Port: os.Getenv("PORT"),
	}

	return cfg, nil
}
