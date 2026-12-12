package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv      string
	Port        int
	DatabaseURL string
	JWTSecret   string
	TokenTTL    time.Duration
}

func Load() (Config, error) {
	// .env hanya untuk pengembangan lokal. Variabel yang sudah ada di proses
	// tetap menang, jadi Docker atau CI bisa mengisinya langsung.
	_ = godotenv.Load()

	port, err := strconv.Atoi(env("PORT", "8080"))
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT tidak valid: %q", env("PORT", ""))
	}

	ttlMinutes, err := strconv.Atoi(env("JWT_TTL_MINUTES", "480"))
	if err != nil || ttlMinutes < 1 {
		return Config{}, fmt.Errorf("JWT_TTL_MINUTES tidak valid: %q", env("JWT_TTL_MINUTES", ""))
	}

	cfg := Config{
		AppEnv:      env("APP_ENV", "development"),
		Port:        port,
		DatabaseURL: env("DATABASE_URL", ""),
		JWTSecret:   env("JWT_SECRET", ""),
		TokenTTL:    time.Duration(ttlMinutes) * time.Minute,
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL belum diisi, salin .env.example menjadi .env")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET minimal 32 karakter, isi dengan nilai acak")
	}
	if strings.HasPrefix(cfg.JWTSecret, "GANTI_") {
		return Config{}, errors.New("JWT_SECRET masih nilai contoh, ganti dengan secret acak")
	}
	return cfg, nil
}

func (c Config) IsProduction() bool {
	return c.AppEnv == "production"
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
