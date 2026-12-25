package seed

import (
	"context"
	"time"

	vehiclemodel "github.com/addyatra/backend/internal/modules/vehicles/model"
)

func (s *seeder) seedVehicles(ctx context.Context) error {
	now := time.Now().UTC()
	for _, v := range demoVehicles() {
		id := demoID("vehicle:" + v.Key)
		driverID := demoID("driver:" + v.DriverKey)
		routeID := demoID("route:" + v.RouteKey)
		row := &vehiclemodel.Vehicle{
			ID: id, PlateNumber: v.Plate, VehicleType: v.Type, Status: v.Status,
			DriverID: &driverID, RouteID: &routeID,
			ScreenWidthCM: v.W, ScreenHeightCM: v.H, IsDemo: true,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := s.saveDemo(ctx, "vehicles.vehicles", id, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}, func() error {
			return s.db.WithContext(ctx).Model(row).Where("id = ? AND is_demo = ?", id, true).
				Select("plate_number", "vehicle_type", "status", "driver_id", "route_id", "screen_width_cm", "screen_height_cm", "is_demo", "updated_at").
				Updates(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
