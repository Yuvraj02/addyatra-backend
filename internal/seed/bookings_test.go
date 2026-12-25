package seed

import (
	"testing"
	"time"

	bookingmodel "github.com/addyatra/backend/internal/modules/bookings/model"
)

func TestBookingSpecsStayConnected(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	specs := bookingSpecs(now)
	if len(specs) != 80 {
		t.Fatalf("expected 80 demo bookings, got %d", len(specs))
	}
	recentCompleted := 0
	for _, spec := range specs {
		if spec.Status != bookingmodel.StatusCompleted {
			continue
		}
		start := now.AddDate(0, 0, spec.OffsetDays)
		created := start.Add(-48 * time.Hour)
		if created.After(now.AddDate(0, 0, -30)) {
			recentCompleted++
		}
	}
	if recentCompleted == 0 {
		t.Fatal("expected recently created completed bookings for 30-day analytics")
	}

	liveByVehicle := map[string][]bookingSpec{}
	for i, spec := range specs {
		veh, ok := demoVehicleByKey(spec.VehicleKey)
		if !ok {
			t.Fatalf("booking %d references unknown vehicle %s", i+1, spec.VehicleKey)
		}
		if _, ok := demoRouteByKey(veh.RouteKey); !ok {
			t.Fatalf("vehicle %s references unknown route %s", veh.Key, veh.RouteKey)
		}
		start := now.AddDate(0, 0, spec.OffsetDays)
		end := start.AddDate(0, 0, spec.Duration)
		switch spec.Status {
		case bookingmodel.StatusActive:
			if start.After(now) || end.Before(now) {
				t.Fatalf("active booking %d is outside its window", i+1)
			}
			if veh.Status != "active" {
				t.Fatalf("active booking %d uses non-active vehicle %s", i+1, veh.Key)
			}
			liveByVehicle[veh.Key] = append(liveByVehicle[veh.Key], spec)
		case bookingmodel.StatusConfirmed:
			if !start.After(now) {
				t.Fatalf("confirmed booking %d has already started", i+1)
			}
			if veh.Status != "active" {
				t.Fatalf("confirmed booking %d uses non-active vehicle %s", i+1, veh.Key)
			}
			liveByVehicle[veh.Key] = append(liveByVehicle[veh.Key], spec)
		case bookingmodel.StatusCompleted:
			if !end.Before(now) {
				t.Fatalf("completed booking %d is still open", i+1)
			}
		}
	}

	for vehicleKey, live := range liveByVehicle {
		for i := 0; i < len(live); i++ {
			aStart := now.AddDate(0, 0, live[i].OffsetDays)
			aEnd := aStart.AddDate(0, 0, live[i].Duration)
			for j := i + 1; j < len(live); j++ {
				bStart := now.AddDate(0, 0, live[j].OffsetDays)
				bEnd := bStart.AddDate(0, 0, live[j].Duration)
				if aStart.Before(bEnd) && bStart.Before(aEnd) {
					t.Fatalf("vehicle %s has overlapping live bookings", vehicleKey)
				}
			}
		}
	}
}

func TestFleetCoversEveryRouteOnce(t *testing.T) {
	seenRoute := map[string]string{}
	seenDriver := map[string]string{}
	for _, veh := range demoVehicles() {
		if prev, ok := seenRoute[veh.RouteKey]; ok {
			t.Fatalf("route %s assigned to %s and %s", veh.RouteKey, prev, veh.Key)
		}
		if prev, ok := seenDriver[veh.DriverKey]; ok {
			t.Fatalf("driver %s assigned to %s and %s", veh.DriverKey, prev, veh.Key)
		}
		seenRoute[veh.RouteKey] = veh.Key
		seenDriver[veh.DriverKey] = veh.Key
	}
	if len(seenRoute) != len(demoRoutes()) {
		t.Fatalf("expected every route to have a vehicle, got %d vehicles for %d routes", len(seenRoute), len(demoRoutes()))
	}
}
