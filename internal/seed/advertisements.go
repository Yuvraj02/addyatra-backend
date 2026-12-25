package seed

import (
	"context"
	"fmt"
	"time"

	admodel "github.com/addyatra/backend/internal/modules/advertisements/model"
)

func (s *seeder) seedAdvertisements(ctx context.Context) error {
	now := time.Now().UTC()
	statuses := []string{"draft", "pending", "approved", "rejected"}
	media := []string{"image", "video"}
	i := 0
	for _, b := range demoBusinesses() {
		for n := 1; n <= 2; n++ {
			i++
			key := fmt.Sprintf("ad-%s-%d", b.Key, n)
			id := demoID("ad:" + key)
			row := &admodel.Advertisement{
				ID: id, BusinessID: demoID("business:" + b.Key),
				Title:     fmt.Sprintf("%s Creative %d", b.Name, n),
				MediaURL:  fmt.Sprintf("/demo-media/%s.%s", key, map[bool]string{true: "mp4", false: "png"}[media[i%2] == "video"]),
				MediaType: media[i%2],
				Status:    statuses[i%len(statuses)],
				IsDemo:    true, CreatedAt: now, UpdatedAt: now,
			}
			if err := s.upsert(ctx, "advertisements.advertisements", id, func() error {
				return s.db.WithContext(ctx).Create(row).Error
			}); err != nil {
				return err
			}
		}
	}
	return nil
}
