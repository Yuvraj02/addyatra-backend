package seed

import (
	"context"
	"time"

	bizmodel "github.com/addyatra/backend/internal/modules/businesses/model"
)

type demoBusiness struct {
	Key, Name, Category, Phone, OwnerKey string
}

func demoBusinesses() []demoBusiness {
	return []demoBusiness{
		{"biz-01", "DEMO - Spice Route Kitchen", "restaurant", "+919811000001", "cust-01"},
		{"biz-02", "DEMO - Urban Thread Boutique", "clothing", "+919811000002", "cust-02"},
		{"biz-03", "DEMO - Pixel Electronics", "electronics", "+919811000003", "cust-03"},
		{"biz-04", "DEMO - Bright Future Academy", "education", "+919811000004", "cust-04"},
		{"biz-05", "DEMO - Nest Homes Realty", "real_estate", "+919811000005", "cust-05"},
		{"biz-06", "DEMO - Iron Pulse Gym", "fitness", "+919811000006", "cust-06"},
		{"biz-07", "DEMO - CareFirst Clinic", "healthcare", "+919811000007", "cust-07"},
		{"biz-08", "DEMO - AutoVista Motors", "automobile", "+919811000008", "cust-08"},
		{"biz-09", "DEMO - FreshBasket Mart", "grocery", "+919811000009", "cust-09"},
		{"biz-10", "DEMO - QuickFix Services", "services", "+919811000010", "cust-10"},
	}
}

func (s *seeder) seedBusinesses(ctx context.Context) error {
	now := time.Now().UTC()
	for _, b := range demoBusinesses() {
		id := demoID("business:" + b.Key)
		row := &bizmodel.Business{
			ID: id, OwnerUserID: demoID("user:" + b.OwnerKey), Name: b.Name,
			Phone: b.Phone, Category: b.Category, Status: "active", IsDemo: true,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := s.saveDemo(ctx, "businesses.businesses", id, func() error {
			return s.db.WithContext(ctx).Create(row).Error
		}, func() error {
			return s.db.WithContext(ctx).Model(row).Where("id = ? AND is_demo = ?", id, true).
				Select("owner_user_id", "name", "phone", "category", "status", "is_demo", "updated_at").
				Updates(row).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
