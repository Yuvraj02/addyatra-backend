package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/addyatra/backend/config"
	"github.com/addyatra/backend/config/db"
	authrepo "github.com/addyatra/backend/internal/modules/auth/repository"
	authsvc "github.com/addyatra/backend/internal/modules/auth/service"
	usersrepo "github.com/addyatra/backend/internal/modules/users/repository"
	userssvc "github.com/addyatra/backend/internal/modules/users/service"
	"github.com/addyatra/backend/pkg/errorsx"
	"github.com/addyatra/backend/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "bootstrap-owner: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	email := strings.TrimSpace(os.Getenv("BOOTSTRAP_OWNER_EMAIL"))
	password := os.Getenv("BOOTSTRAP_OWNER_PASSWORD")
	fullName := strings.TrimSpace(getEnv("BOOTSTRAP_OWNER_NAME", "AddYatra Owner"))
	phone := strings.TrimSpace(getEnv("BOOTSTRAP_OWNER_PHONE", ""))

	if email == "" || password == "" {
		return fmt.Errorf("BOOTSTRAP_OWNER_EMAIL and BOOTSTRAP_OWNER_PASSWORD are required")
	}
	if len(password) < 8 {
		return fmt.Errorf("BOOTSTRAP_OWNER_PASSWORD must be at least 8 characters")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New("bootstrap-owner", cfg.LogLevel)

	gdb, err := db.NewPostgres(cfg.Postgres)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close(gdb) }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.Ping(ctx, gdb); err != nil {
		return err
	}

	userRepo := usersrepo.New(gdb)
	userSvc := userssvc.New(userRepo)
	authRepo := authrepo.New(gdb)
	tokenSvc := authsvc.NewTokenService(cfg.EffectiveJWTSecret(), cfg.JWTAccessTokenTTL)
	authSvc := authsvc.New(authRepo, userSvc, tokenSvc)

	if existing, err := userSvc.GetUserByEmail(ctx, email); err == nil {
		log.Info("owner already exists; skipping", "email", existing.Email, "user_id", existing.ID)
		return nil
	} else if err != errorsx.ErrNotFound {
		return err
	}

	result, err := authSvc.RegisterOwner(ctx, authsvc.RegisterOwnerInput{
		Email:    email,
		Password: password,
		FullName: fullName,
		Phone:    phone,
	})
	if err != nil {
		return err
	}
	log.Info("owner created", "email", result.User.Email, "user_id", result.User.ID)
	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
