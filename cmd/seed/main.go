package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/addyatra/backend/config"
	"github.com/addyatra/backend/config/db"
	"github.com/addyatra/backend/internal/seed"
	"github.com/addyatra/backend/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "seed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	env := strings.ToLower(cfg.AppEnv)
	force := os.Getenv("SEED_FORCE") == "1"
	if env == "production" && !force {
		return fmt.Errorf("refusing to seed production (set SEED_FORCE=1 to override explicitly)")
	}
	if env != "development" && env != "demo" && env != "local" && !force {
		return fmt.Errorf("seed allowed for APP_ENV=development|demo|local (or SEED_FORCE=1); got %q", cfg.AppEnv)
	}

	log := logger.New("seed", cfg.LogLevel)
	gdb, err := db.NewPostgres(cfg.Postgres)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close(gdb) }()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := db.Ping(ctx, gdb); err != nil {
		return fmt.Errorf("database ping: %w", err)
	}

	// Lightweight migration presence check.
	var n int64
	if err := gdb.WithContext(ctx).Raw(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='bookings' AND table_name='bookings'`).Scan(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("migrations appear missing; run make migrate first")
	}

	result, err := seed.Run(ctx, gdb, log)
	if err != nil {
		return err
	}
	log.Info("seed complete", "created", result.Created, "updated", result.Updated, "skipped", result.Skipped)
	fmt.Printf("created=%v\nupdated=%v\nskipped=%v\n", result.Created, result.Updated, result.Skipped)
	return nil
}
