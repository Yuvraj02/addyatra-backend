package seed

import (
	"context"
	"time"

	drivermodel "github.com/addyatra/backend/internal/modules/drivers/model"
)

func (s *seeder) seedDrivers(ctx context.Context) error {
	now := time.Now().UTC()
	for _, r := range demoDrivers() {
		id := demoID("driver:" + r.Key)
		row := &drivermodel.Driver{
			ID: id, UserID: demoID("user:" + r.UserKey), LicenseNo: r.License,
			Phone: r.Phone, Status: "active", IsDemo: true, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.saveDemo(ctx, "drivers.drivers", id, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}, func() error {
			return s.db.WithContext(ctx).Model(row).Where("id = ? AND is_demo = ?", id, true).
				Select("user_id", "license_no", "phone", "status", "is_demo", "updated_at").
				Updates(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
