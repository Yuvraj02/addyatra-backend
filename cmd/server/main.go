package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/addyatra/backend/config"
	"github.com/addyatra/backend/config/db"
	adshandler "github.com/addyatra/backend/internal/modules/advertisements/handler"
	adsrepo "github.com/addyatra/backend/internal/modules/advertisements/repository"
	adssvc "github.com/addyatra/backend/internal/modules/advertisements/service"
	analyticshandler "github.com/addyatra/backend/internal/modules/analytics/handler"
	analyticsrepo "github.com/addyatra/backend/internal/modules/analytics/repository"
	analyticssvc "github.com/addyatra/backend/internal/modules/analytics/service"
	authhandler "github.com/addyatra/backend/internal/modules/auth/handler"
	authrepo "github.com/addyatra/backend/internal/modules/auth/repository"
	authsvc "github.com/addyatra/backend/internal/modules/auth/service"
	bookingshandler "github.com/addyatra/backend/internal/modules/bookings/handler"
	bookingsrepo "github.com/addyatra/backend/internal/modules/bookings/repository"
	bookingssvc "github.com/addyatra/backend/internal/modules/bookings/service"
	businesseshandler "github.com/addyatra/backend/internal/modules/businesses/handler"
	businessesrepo "github.com/addyatra/backend/internal/modules/businesses/repository"
	businessessvc "github.com/addyatra/backend/internal/modules/businesses/service"
	drivershandler "github.com/addyatra/backend/internal/modules/drivers/handler"
	driversrepo "github.com/addyatra/backend/internal/modules/drivers/repository"
	driverssvc "github.com/addyatra/backend/internal/modules/drivers/service"
	paymentshandler "github.com/addyatra/backend/internal/modules/payments/handler"
	paymentsrepo "github.com/addyatra/backend/internal/modules/payments/repository"
	paymentssvc "github.com/addyatra/backend/internal/modules/payments/service"
	routeshandler "github.com/addyatra/backend/internal/modules/routes/handler"
	routesrepo "github.com/addyatra/backend/internal/modules/routes/repository"
	routessvc "github.com/addyatra/backend/internal/modules/routes/service"
	usershandler "github.com/addyatra/backend/internal/modules/users/handler"
	usersrepo "github.com/addyatra/backend/internal/modules/users/repository"
	userssvc "github.com/addyatra/backend/internal/modules/users/service"
	vehicleshandler "github.com/addyatra/backend/internal/modules/vehicles/handler"
	vehiclesrepo "github.com/addyatra/backend/internal/modules/vehicles/repository"
	vehiclessvc "github.com/addyatra/backend/internal/modules/vehicles/service"
	httpserver "github.com/addyatra/backend/internal/transport/http"
	"github.com/addyatra/backend/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "addyatra-backend fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	log := logger.New(cfg.Service, cfg.LogLevel)
	log.Info("starting", "env", cfg.AppEnv, "port", cfg.HTTPPort)

	gdb, err := db.NewPostgres(cfg.Postgres)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer func() {
		if cerr := db.Close(gdb); cerr != nil {
			log.Error("database close", "error", cerr)
		}
	}()

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.Ping(pingCtx, gdb); err != nil {
		return fmt.Errorf("database ping: %w", err)
	}

	// Repositories
	userRepo := usersrepo.New(gdb)
	authRepo := authrepo.New(gdb)
	businessRepo := businessesrepo.New(gdb)
	vehicleRepo := vehiclesrepo.New(gdb)
	driverRepo := driversrepo.New(gdb)
	routeRepo := routesrepo.New(gdb)
	adRepo := adsrepo.New(gdb)
	bookingRepo := bookingsrepo.New(gdb)
	paymentRepo := paymentsrepo.New(gdb)
	analyticsRepo := analyticsrepo.New(gdb)

	// Services
	tokenSvc := authsvc.NewTokenService(cfg.EffectiveJWTSecret(), cfg.JWTAccessTokenTTL)
	userSvc := userssvc.New(userRepo)
	authSvc := authsvc.New(authRepo, userSvc, tokenSvc)
	businessSvc := businessessvc.New(businessRepo)
	vehicleSvc := vehiclessvc.New(vehicleRepo)
	driverSvc := driverssvc.New(driverRepo)
	authSvc.WithDriverProfiles(driverSvc)
	routeSvc := routessvc.New(routeRepo)
	adSvc := adssvc.New(adRepo)
	bookingSvc := bookingssvc.New(bookingRepo)
	paymentSvc := paymentssvc.New(paymentRepo)
	_ = analyticsRepo // domain events retained for future tracking ingestion
	analyticsSvc := analyticssvc.New(bookingRepo, paymentRepo, vehicleRepo)

	// Handlers
	deps := httpserver.Dependencies{
		Log:               log,
		CORSOrigins:       cfg.CORSAllowedOrigins,
		Tokens:            tokenSvc,
		AuthHandler:       authhandler.New(authSvc),
		UsersHandler:      usershandler.New(userSvc),
		BusinessesHandler: businesseshandler.New(businessSvc),
		VehiclesHandler:   vehicleshandler.New(vehicleSvc),
		DriversHandler:    drivershandler.New(driverSvc),
		RoutesHandler:     routeshandler.New(routeSvc),
		AdsHandler:        adshandler.New(adSvc),
		BookingsHandler:   bookingshandler.New(bookingSvc),
		PaymentsHandler:   paymentshandler.New(paymentSvc),
		AnalyticsHandler:  analyticshandler.New(analyticsSvc),
	}

	addr := fmt.Sprintf(":%d", cfg.HTTPPort)
	srv := httpserver.NewServer(addr, httpserver.NewRouter(deps))

	errCh := make(chan error, 1)
	go func() {
		log.Info("http listening", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case sig := <-sigCh:
		log.Info("shutdown signal", "signal", sig.String())
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("http shutdown: %w", err)
	}
	log.Info("shutdown complete")
	return nil
}
