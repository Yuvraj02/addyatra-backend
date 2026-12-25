package seed

import (
	"context"
	"time"

	"github.com/addyatra/backend/internal/modules/auth/helpers"
	authmodel "github.com/addyatra/backend/internal/modules/auth/model"
)

// DemoPassword is the shared password for all demo accounts.
const DemoPassword = "Demo@12345"

func (s *seeder) seedCredentials(ctx context.Context) error {
	hash, err := helpers.HashPassword(DemoPassword)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, p := range demoPeople() {
		userID := demoID("user:" + p.Key)
		credID := demoID("cred:" + p.Key)
		cred := &authmodel.Credential{
			ID: credID, UserID: userID, PasswordHash: hash,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := s.saveByID(ctx, "auth.credentials", credID, func() error {
			return s.db.WithContext(ctx).Create(cred).Error
		}, func() error {
			return s.db.WithContext(ctx).Model(cred).Where("id = ?", credID).
				Select("user_id", "password_hash", "updated_at").
				Updates(cred).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
