package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/addyatra/backend/config/db"
)

// Config is loaded once at process start.
type Config struct {
	AppEnv   string
	Service  string
	HTTPPort int
	LogLevel string

	Postgres db.Config

	JWTSecret          string
	JWTAccessTokenTTL  time.Duration
	CORSAllowedOrigins string
	ShutdownTimeout    time.Duration
}

// Load reads environment variables and validates required fields.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:             getEnv("APP_ENV", "development"),
		Service:            getEnv("SERVICE_NAME", "addyatra-backend"),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		CORSAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,https://addyatra-frontend.vercel.app"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		Postgres: db.Config{
			URL:      os.Getenv("DATABASE_URL"),
			Host:     getEnv("DATABASE_HOST", "localhost"),
			Name:     getEnv("DATABASE_NAME", "addyatra"),
			User:     getEnv("DATABASE_USER", "addyatra"),
			Password: getEnv("DATABASE_PASSWORD", "addyatra"),
			SSLMode:  getEnv("DATABASE_SSLMODE", "disable"),
		},
	}

	var err error
	cfg.HTTPPort, err = getEnvInt("APP_PORT", 8080)
	if err != nil {
		return Config{}, err
	}
	if p := os.Getenv("PORT"); p != "" {
		if n, perr := strconv.Atoi(p); perr == nil && n > 0 {
			cfg.HTTPPort = n
		}
	}

	cfg.Postgres.Port, err = getEnvInt("DATABASE_PORT", 5432)
	if err != nil {
		return Config{}, err
	}
	cfg.Postgres.MaxOpenConns, err = getEnvInt("DB_MAX_OPEN_CONNS", 25)
	if err != nil {
		return Config{}, err
	}
	cfg.Postgres.MaxIdleConns, err = getEnvInt("DB_MAX_IDLE_CONNS", 5)
	if err != nil {
		return Config{}, err
	}
	cfg.Postgres.ConnMaxLifetime, err = getEnvDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute)
	if err != nil {
		return Config{}, err
	}
	cfg.JWTAccessTokenTTL, err = getEnvDuration("JWT_ACCESS_TOKEN_TTL", 24*time.Hour)
	if err != nil {
		return Config{}, err
	}
	cfg.ShutdownTimeout, err = getEnvDuration("SHUTDOWN_TIMEOUT", 15*time.Second)
	if err != nil {
		return Config{}, err
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	if c.HTTPPort <= 0 {
		return fmt.Errorf("APP_PORT must be positive")
	}
	if err := c.Postgres.Validate(); err != nil {
		return err
	}
	if c.JWTSecret == "" {
		if c.AppEnv == "production" {
			return fmt.Errorf("missing required env: JWT_SECRET")
		}
	}
	if c.AppEnv == "production" && len(c.JWTSecret) < 16 {
		return fmt.Errorf("JWT_SECRET must be at least 16 characters in production")
	}
	return nil
}

// EffectiveJWTSecret returns JWT_SECRET, or a development-only default.
func (c Config) EffectiveJWTSecret() string {
	if c.JWTSecret != "" {
		return c.JWTSecret
	}
	return "dev-only-insecure-jwt-secret-change-me"
}
