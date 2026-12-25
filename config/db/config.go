package db

import (
	"fmt"
	"time"
)

// Config holds Postgres connection settings.
type Config struct {
	URL             string
	Host            string
	Port            int
	Name            string
	User            string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DSN builds a connection string. Prefer URL when set. Never log this value.
func (c Config) DSN() string {
	if c.URL != "" {
		return c.URL
	}
	ssl := c.SSLMode
	if ssl == "" {
		ssl = "disable"
	}
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, ssl,
	)
}

// Validate checks required connection fields when DATABASE_URL is unset.
func (c Config) Validate() error {
	if c.URL != "" {
		return nil
	}
	required := map[string]string{
		"DATABASE_HOST":     c.Host,
		"DATABASE_NAME":     c.Name,
		"DATABASE_USER":     c.User,
		"DATABASE_PASSWORD": c.Password,
	}
	for k, v := range required {
		if v == "" {
			return fmt.Errorf("missing required env: %s (or DATABASE_URL)", k)
		}
	}
	return nil
}
