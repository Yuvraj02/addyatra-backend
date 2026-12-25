package seed

import (
	"context"
	"time"

	drivermodel "github.com/addyatra/backend/internal/modules/drivers/model"
)

func (s *seeder) seedDrivers(ctx context.Context) error {
	now := time.Now().UTC()
	rows := []struct {
		Key, UserKey, License, Phone string
	}{
		{"drv-1", "driver-1", "MP04-DEMO-1001", "+919800000101"},
		{"drv-2", "driver-2", "MP04-DEMO-1002", "+919800000102"},
		{"drv-3", "driver-3", "MP04-DEMO-1003", "+919800000103"},
	}
	for _, r := range rows {
		id := demoID("driver:" + r.Key)
		row := &drivermodel.Driver{
			ID: id, UserID: demoID("user:" + r.UserKey), LicenseNo: r.License,
			Phone: r.Phone, Status: "active", IsDemo: true, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.upsert(ctx, "drivers.drivers", id, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
