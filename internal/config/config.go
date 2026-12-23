package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DB_DSN string
	Addr   string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, errors.New("could not load .env")
	}
	dsn := os.Getenv("TODO_DB_DSN")
	if strings.TrimSpace(dsn) == "" {
		return Config{}, errors.New("TODO_DB_DSN environment variable is required")
	}
	addr := os.Getenv("TODO_HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	return Config{DB_DSN: dsn, Addr: addr}, nil
}
