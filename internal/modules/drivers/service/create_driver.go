package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/addyatra/backend/internal/modules/drivers/model"
	"github.com/addyatra/backend/pkg/errorsx"
)

type CreateDriverInput struct {
	UserID    string
	LicenseNo string
	Phone     string
	IsDemo    bool
}

func (s *Service) CreateDriver(ctx context.Context, input CreateDriverInput) (*model.Driver, error) {
	license := strings.TrimSpace(input.LicenseNo)
	if input.UserID == "" || license == "" {
		return nil, fmt.Errorf("%w: user_id and license_no are required", errorsx.ErrInvalidArgument)
	}
	now := time.Now().UTC()
	driver := &model.Driver{
		ID:        uuid.NewString(),
		UserID:    input.UserID,
		LicenseNo: license,
		Phone:     strings.TrimSpace(input.Phone),
		Status:    "active",
		IsDemo:    input.IsDemo,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.Create(ctx, driver); err != nil {
		return nil, err
	}
	return driver, nil
}

// CreateDriverProfile satisfies auth DriverProfileCreator.
func (s *Service) CreateDriverProfile(ctx context.Context, userID, licenseNo, phone string) (string, error) {
	d, err := s.CreateDriver(ctx, CreateDriverInput{
		UserID:    userID,
		LicenseNo: licenseNo,
		Phone:     phone,
	})
	if err != nil {
		return "", err
	}
	return d.ID, nil
}
