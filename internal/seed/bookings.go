package seed

import (
	"context"
	"fmt"
	"time"

	bookingmodel "github.com/addyatra/backend/internal/modules/bookings/model"
)

const (
	priceWeeklyPaise  int64 = 700_000   // ₹7,000
	priceMonthlyPaise int64 = 3_000_000 // ₹30,000
)

type bookingSpec struct {
	OffsetDays int
	Duration   int // days
	Status     string
	Plan       string
	BizIdx     int
	VehIdx     int
	RouteIdx   int
}

func bookingSpecs(now time.Time) []bookingSpec {
	// Deterministic ~95 bookings across windows.
	var specs []bookingSpec
	statuses := []string{
		bookingmodel.StatusCompleted, bookingmodel.StatusCompleted, bookingmodel.StatusCompleted,
		bookingmodel.StatusActive, bookingmodel.StatusConfirmed, bookingmodel.StatusPending,
		bookingmodel.StatusCancelled, bookingmodel.StatusRejected, bookingmodel.StatusCompleted,
	}
	plans := []string{bookingmodel.PlanWeekly, bookingmodel.PlanMonthly}
	biz := demoBusinesses()
	routes := demoRoutes()
	vehicles := []string{"veh-1", "veh-2", "veh-3", "veh-4", "veh-5", "veh-6"}

	// Historical spread: last 12 months
	for month := 1; month <= 12; month++ {
		for n := 0; n < 5; n++ {
			i := len(specs)
			offset := -(month*30 + (n * 3))
			status := statuses[i%len(statuses)]
			plan := plans[i%2]
			dur := 7
			if plan == bookingmodel.PlanMonthly {
				dur = 30
			}
			// Force logical consistency for active/upcoming relative to "now" later.
			specs = append(specs, bookingSpec{
				OffsetDays: offset, Duration: dur, Status: status, Plan: plan,
				BizIdx: i % len(biz), VehIdx: i % len(vehicles), RouteIdx: i % len(routes),
			})
		}
	}
	// Dense recent window: last 14 days + upcoming
	for n := 0; n < 20; n++ {
		i := len(specs)
		offset := -14 + n // -14..5
		plan := plans[i%2]
		dur := 7
		if plan == bookingmodel.PlanMonthly {
			dur = 30
		}
		status := bookingmodel.StatusCompleted
		start := now.AddDate(0, 0, offset)
		end := start.AddDate(0, 0, dur)
		switch {
		case end.Before(now) && start.Before(now):
			status = bookingmodel.StatusCompleted
		case !start.After(now) && !end.Before(now):
			status = bookingmodel.StatusActive
		case start.After(now):
			status = bookingmodel.StatusConfirmed
		}
		if n%7 == 0 {
			status = bookingmodel.StatusPending
		}
		if n%11 == 0 {
			status = bookingmodel.StatusCancelled
		}
		specs = append(specs, bookingSpec{
			OffsetDays: offset, Duration: dur, Status: status, Plan: plan,
			BizIdx: i % len(biz), VehIdx: i % len(vehicles), RouteIdx: i % len(routes),
		})
	}
	_ = vehicles
	return specs
}

func (s *seeder) seedBookings(ctx context.Context) error {
	now := time.Date(time.Now().UTC().Year(), time.Now().UTC().Month(), time.Now().UTC().Day(), 12, 0, 0, 0, time.UTC)
	biz := demoBusinesses()
	routes := demoRoutes()
	vehicles := []string{"veh-1", "veh-2", "veh-3", "veh-4", "veh-5", "veh-6"}
	specs := bookingSpecs(now)

	for i, spec := range specs {
		key := fmt.Sprintf("booking-%03d", i+1)
		id := demoID("booking:" + key)
		b := biz[spec.BizIdx]
		route := routes[spec.RouteIdx]
		vehKey := vehicles[spec.VehIdx]
		vehID := demoID("vehicle:" + vehKey)
		start := now.AddDate(0, 0, spec.OffsetDays)
		end := start.AddDate(0, 0, spec.Duration)
		price := priceWeeklyPaise
		if spec.Plan == bookingmodel.PlanMonthly {
			price = priceMonthlyPaise
		}
		adID := demoID(fmt.Sprintf("ad:ad-%s-1", b.Key))
		row := &bookingmodel.Booking{
			ID: id, BusinessID: demoID("business:" + b.Key), AdvertisementID: adID,
			RouteID: demoID("route:" + route.Key), VehicleID: &vehID,
			CustomerUserID: demoID("user:" + b.OwnerKey),
			Status:         spec.Status, PlanType: spec.Plan, PriceCents: price, Currency: "INR",
			StartsAt: start, EndsAt: end, IsDemo: true,
			CreatedAt: start.Add(-48 * time.Hour), UpdatedAt: start,
		}
		if err := s.upsert(ctx, "bookings.bookings", id, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
