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
	Duration   int
	Status     string
	Plan       string
	BizIdx     int
	VehicleKey string
}

func planDuration(plan string) int {
	if plan == bookingmodel.PlanMonthly {
		return 30
	}
	return 7
}

func bookingSpecs(now time.Time) []bookingSpec {
	vehicles := demoVehicles()
	active := activeDemoVehicles()
	biz := demoBusinesses()
	plans := []string{bookingmodel.PlanWeekly, bookingmodel.PlanMonthly}
	var specs []bookingSpec

	for i := 0; i < 52; i++ {
		plan := plans[i%2]
		dur := planDuration(plan)
		status := bookingmodel.StatusCompleted
		switch {
		case i%11 == 0:
			status = bookingmodel.StatusCancelled
		case i%13 == 0:
			status = bookingmodel.StatusRejected
		}
		specs = append(specs, bookingSpec{
			OffsetDays: -(dur + 3 + i*2),
			Duration:   dur,
			Status:     status,
			Plan:       plan,
			BizIdx:     i % len(biz),
			VehicleKey: vehicles[i%len(vehicles)].Key,
		})
	}
	for i := 0; i < 8; i++ {
		veh := vehicles[i%len(vehicles)]
		specs = append(specs, bookingSpec{
			OffsetDays: -(10 + i),
			Duration:   7,
			Status:     bookingmodel.StatusCompleted,
			Plan:       bookingmodel.PlanWeekly,
			BizIdx:     (i + 2) % len(biz),
			VehicleKey: veh.Key,
		})
	}

	for i, veh := range active {
		plan := plans[i%2]
		specs = append(specs, bookingSpec{
			OffsetDays: -2, Duration: 7, Status: bookingmodel.StatusActive, Plan: plan,
			BizIdx: i % len(biz), VehicleKey: veh.Key,
		})
	}
	for i, veh := range active {
		plan := plans[(i+1)%2]
		specs = append(specs, bookingSpec{
			OffsetDays: 8, Duration: 7, Status: bookingmodel.StatusConfirmed, Plan: plan,
			BizIdx: (i + 3) % len(biz), VehicleKey: veh.Key,
		})
	}
	for i, veh := range active {
		specs = append(specs, bookingSpec{
			OffsetDays: 16, Duration: 7, Status: bookingmodel.StatusPending, Plan: bookingmodel.PlanWeekly,
			BizIdx: (i + 6) % len(biz), VehicleKey: veh.Key,
		})
	}
	for i := 0; i < 5; i++ {
		veh := vehicles[i%len(vehicles)]
		specs = append(specs, bookingSpec{
			OffsetDays: -(20 + i*4), Duration: 7, Status: bookingmodel.StatusCancelled, Plan: bookingmodel.PlanWeekly,
			BizIdx: (i + 1) % len(biz), VehicleKey: veh.Key,
		})
	}
	return specs
}

func seedNow() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
}

func (s *seeder) seedBookings(ctx context.Context) error {
	now := seedNow()
	biz := demoBusinesses()
	specs := bookingSpecs(now)

	for i, spec := range specs {
		veh, ok := demoVehicleByKey(spec.VehicleKey)
		if !ok {
			return fmt.Errorf("unknown demo vehicle %s", spec.VehicleKey)
		}
		key := fmt.Sprintf("booking-%03d", i+1)
		id := demoID("booking:" + key)
		b := biz[spec.BizIdx]
		vehID := demoID("vehicle:" + veh.Key)
		start := now.AddDate(0, 0, spec.OffsetDays)
		end := start.AddDate(0, 0, spec.Duration)
		price := priceWeeklyPaise
		if spec.Plan == bookingmodel.PlanMonthly {
			price = priceMonthlyPaise
		}
		createdAt := start.Add(-48 * time.Hour)
		if createdAt.After(now) {
			createdAt = now.Add(-24 * time.Hour)
		}
		row := &bookingmodel.Booking{
			ID: id, BusinessID: demoID("business:" + b.Key),
			AdvertisementID: demoID("ad:" + approvedAdKey(b.Key)),
			RouteID:         demoID("route:" + veh.RouteKey), VehicleID: &vehID,
			CustomerUserID: demoID("user:" + b.OwnerKey),
			Status:         spec.Status, PlanType: spec.Plan, PriceCents: price, Currency: "INR",
			StartsAt: start, EndsAt: end, IsDemo: true,
			CreatedAt: createdAt, UpdatedAt: now,
		}
		if err := s.saveDemo(ctx, "bookings.bookings", id, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}, func() error {
			return s.db.WithContext(ctx).Model(row).Where("id = ? AND is_demo = ?", id, true).
				Select("business_id", "advertisement_id", "route_id", "vehicle_id", "customer_user_id", "status", "plan_type", "price_cents", "currency", "starts_at", "ends_at", "is_demo", "created_at", "updated_at").
				Updates(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
