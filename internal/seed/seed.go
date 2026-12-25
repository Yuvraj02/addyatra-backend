package seed

import (
	"context"
	"fmt"
	"log/slog"

	"gorm.io/gorm"
)

// Result summarizes idempotent seed writes.
type Result struct {
	Created map[string]int `json:"created"`
	Updated map[string]int `json:"updated"`
	Skipped map[string]int `json:"skipped"`
}

// Run inserts or repairs deterministic DEMO records in dependency order.
func Run(ctx context.Context, db *gorm.DB, log *slog.Logger) (*Result, error) {
	res := &Result{
		Created: map[string]int{},
		Updated: map[string]int{},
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

func (s *seeder) saveDemo(ctx context.Context, table, id string, create, update func() error) error {
	var count int64
	if err := s.db.WithContext(ctx).Table(table).Where("id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		if err := create(); err != nil {
			return err
		}
		s.res.Created[table]++
		return nil
	}

	var isDemo bool
	if err := s.db.WithContext(ctx).Table(table).Select("is_demo").Where("id = ?", id).Scan(&isDemo).Error; err != nil {
		return err
	}
	if !isDemo {
		s.res.Skipped[table]++
		return nil
	}
	if err := update(); err != nil {
		return err
	}
	s.res.Updated[table]++
	return nil
}

func (s *seeder) saveByID(ctx context.Context, table, id string, create, update func() error) error {
	var count int64
	if err := s.db.WithContext(ctx).Table(table).Where("id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		if err := create(); err != nil {
			return err
		}
		s.res.Created[table]++
		return nil
	}
	if err := update(); err != nil {
		return err
	}
	s.res.Updated[table]++
	return nil
}
