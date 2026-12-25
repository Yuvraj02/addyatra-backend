package seed

import (
	"context"
	"fmt"
	"log/slog"

	"gorm.io/gorm"
)

// Result summarizes idempotent seed inserts.
type Result struct {
	Created map[string]int `json:"created"`
	Skipped map[string]int `json:"skipped"`
}

// Run inserts deterministic DEMO records in dependency order.
func Run(ctx context.Context, db *gorm.DB, log *slog.Logger) (*Result, error) {
	res := &Result{
		Created: map[string]int{},
		Skipped: map[string]int{},
	}
	s := &seeder{db: db, log: log, res: res}

	steps := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"users", s.seedUsers},
		{"credentials", s.seedCredentials},
		{"businesses", s.seedBusinesses},
		{"drivers", s.seedDrivers},
		{"routes", s.seedRoutes},
		{"vehicles", s.seedVehicles},
		{"advertisements", s.seedAdvertisements},
		{"bookings", s.seedBookings},
		{"payments", s.seedPayments},
	}

	for _, step := range steps {
		log.Info("seeding", "module", step.name)
		if err := step.fn(ctx); err != nil {
			return res, fmt.Errorf("seed %s: %w", step.name, err)
		}
	}
	return res, nil
}

type seeder struct {
	db  *gorm.DB
	log *slog.Logger
	res *Result
}

func (s *seeder) upsert(ctx context.Context, table string, id string, create func() error) error {
	var count int64
	if err := s.db.WithContext(ctx).Table(table).Where("id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		s.res.Skipped[table]++
		return nil
	}
	if err := create(); err != nil {
		return err
	}
	s.res.Created[table]++
	return nil
}
