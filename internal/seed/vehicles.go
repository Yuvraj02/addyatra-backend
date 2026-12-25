package seed

import (
	"context"
	"time"

	vehiclemodel "github.com/addyatra/backend/internal/modules/vehicles/model"
)

func (s *seeder) seedVehicles(ctx context.Context) error {
	now := time.Now().UTC()
	type row struct {
		Key, Plate, Type, Status, DriverKey, RouteKey string
		W, H                                          int
	}
	vehicles := []row{
		{"veh-1", "MP04-AB-1001", "mini_truck", vehiclemodel.StatusActive, "drv-1", "route-hoshi", 150, 75},
		{"veh-2", "MP04-AB-1002", "van", vehiclemodel.StatusActive, "drv-2", "route-kolar", 140, 70},
		{"veh-3", "MP04-AB-1003", "mini_truck", vehiclemodel.StatusActive, "drv-3", "route-mpnagar", 160, 80},
		{"veh-4", "MP04-AB-1004", "van", vehiclemodel.StatusInactive, "drv-1", "route-newmarket", 130, 65},
		{"veh-5", "MP04-AB-1005", "mini_truck", vehiclemodel.StatusMaintenance, "drv-2", "route-arera", 155, 78},
		{"veh-6", "MP04-AB-1006", "van", vehiclemodel.StatusActive, "drv-3", "route-bhel", 145, 72},
	}
	for _, v := range vehicles {
		id := demoID("vehicle:" + v.Key)
		driverID := demoID("driver:" + v.DriverKey)
		routeID := demoID("route:" + v.RouteKey)
		row := &vehiclemodel.Vehicle{
			ID: id, PlateNumber: v.Plate, VehicleType: v.Type, Status: v.Status,
			DriverID: &driverID, RouteID: &routeID,
			ScreenWidthCM: v.W, ScreenHeightCM: v.H, IsDemo: true,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := s.upsert(ctx, "vehicles.vehicles", id, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
