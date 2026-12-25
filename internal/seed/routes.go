package seed

import (
	"context"
	"time"

	routemodel "github.com/addyatra/backend/internal/modules/routes/model"
)

type demoRoute struct {
	Key, Name, Start, End string
	Minutes               int
	KM                    float64
}

func demoRoutes() []demoRoute {
	return []demoRoute{
		{"route-hoshi", "DEMO - Hoshangabad Road", "Misrod", "ISBT", 75, 18.5},
		{"route-kolar", "DEMO - Kolar Road", "Kolar", "DB Mall", 60, 14.2},
		{"route-mpnagar", "DEMO - M.P. Nagar Circuit", "Zone I", "Zone II", 45, 8.0},
		{"route-newmarket", "DEMO - New Market Loop", "New Market", "Royal Market", 40, 6.5},
		{"route-arera", "DEMO - Arera Colony", "E-5", "Board Office", 50, 9.8},
		{"route-bhel", "DEMO - BHEL Township", "Piplani", "Indrapuri", 55, 12.0},
		{"route-lalghati", "DEMO - Lalghati Corridor", "Lalghati", "Airport Road", 70, 16.4},
	}
}

func demoRouteByKey(key string) (demoRoute, bool) {
	for _, r := range demoRoutes() {
		if r.Key == key {
			return r, true
		}
	}
	return demoRoute{}, false
}

func (s *seeder) seedRoutes(ctx context.Context) error {
	now := time.Now().UTC()
	for _, r := range demoRoutes() {
		id := demoID("route:" + r.Key)
		row := &routemodel.Route{
			ID: id, Name: r.Name, Description: "Bhopal advertising corridor",
			StartLocation: r.Start, EndLocation: r.End,
			EstimatedDurationMinutes: r.Minutes, DistanceKM: r.KM,
			Status: "active", IsDemo: true, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.saveDemo(ctx, "routes.routes", id, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}, func() error {
			return s.db.WithContext(ctx).Model(row).Where("id = ? AND is_demo = ?", id, true).
				Select("name", "description", "start_location", "end_location", "estimated_duration_minutes", "distance_km", "status", "is_demo", "updated_at").
				Updates(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
