package seed

import (
	"context"
	"fmt"
	"time"

	admodel "github.com/addyatra/backend/internal/modules/advertisements/model"
)

func (s *seeder) seedAdvertisements(ctx context.Context) error {
	now := time.Now().UTC()
	reviewStatuses := []string{"draft", "pending", "rejected"}
	media := []string{"image", "video"}
	i := 0
	for _, b := range demoBusinesses() {
		for n := 1; n <= 2; n++ {
			i++
			key := fmt.Sprintf("ad-%s-%d", b.Key, n)
			id := demoID("ad:" + key)
			status := "approved"
			if n == 2 {
				status = reviewStatuses[i%len(reviewStatuses)]
			}
			row := &admodel.Advertisement{
				ID: id, BusinessID: demoID("business:" + b.Key),
				Title:     fmt.Sprintf("%s Creative %d", b.Name, n),
				MediaURL:  fmt.Sprintf("/demo-media/%s.%s", key, map[bool]string{true: "mp4", false: "png"}[media[i%2] == "video"]),
				MediaType: media[i%2],
				Status:    status,
				IsDemo:    true, CreatedAt: now, UpdatedAt: now,
			}
			if err := s.saveDemo(ctx, "advertisements.advertisements", id, func() error {
				return s.db.WithContext(ctx).Create(row).Error
			}, func() error {
				return s.db.WithContext(ctx).Model(row).Where("id = ? AND is_demo = ?", id, true).
					Select("business_id", "title", "media_url", "media_type", "status", "is_demo", "updated_at").
					Updates(row).Error
			}); err != nil {
				return err
			}
		}
	}
	return nil
}
