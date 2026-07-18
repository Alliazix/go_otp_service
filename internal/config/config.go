package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort string
	BaseURL    string
	TokenTTL   time.Duration
}

func LoadConfig() *Config {
	// Читаем порт из .env, если его там нет — ставим :8080 по умолчанию
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = ":8080"
	}

	// Читаем TTL в минутах, если пусто или ошибка — ставим 10 минут
	ttlMinutesStr := os.Getenv("TOKEN_TTL_MINUTES")
	ttl := 10 * time.Minute
	if ttlMinutesStr != "" {
		if minutes, err := strconv.Atoi(ttlMinutesStr); err == nil {
			ttl = time.Duration(minutes) * time.Minute
		}
	}

	return &Config{
		ServerPort: port,
		BaseURL:    "http://localhost" + port + "/api/v1/verify?token=",
		TokenTTL:   ttl,
	}
}
