package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/addyatra/backend/internal/modules/auth/helpers"
	authmodel "github.com/addyatra/backend/internal/modules/auth/model"
	usermodel "github.com/addyatra/backend/internal/modules/users/model"
	usersvc "github.com/addyatra/backend/internal/modules/users/service"
	"github.com/addyatra/backend/pkg/errorsx"
)

// RegisterDriverInput is OWNER-provisioned driver creation.
type RegisterDriverInput struct {
	Email     string
	FullName  string
	Phone     string
	LicenseNo string
	Password  string // optional; generated if empty
}

type RegisterDriverResult struct {
	User              *usermodel.User `json:"user"`
	TemporaryPassword string          `json:"temporary_password,omitempty"`
}

// DriverProfileCreator creates the drivers.drivers row after user+credential exist.
type DriverProfileCreator interface {
	CreateDriverProfile(ctx context.Context, userID, licenseNo, phone string) (string, error)
}

func (s *Service) WithDriverProfiles(creator DriverProfileCreator) {
	s.drivers = creator
}

func (s *Service) RegisterDriver(ctx context.Context, input RegisterDriverInput) (*RegisterDriverResult, error) {
	if s.drivers == nil {
		return nil, fmt.Errorf("%w: driver provisioning not configured", errorsx.ErrInternal)
	}

	email := strings.TrimSpace(strings.ToLower(input.Email))
	fullName := strings.TrimSpace(input.FullName)
	phone := strings.TrimSpace(input.Phone)
	license := strings.TrimSpace(input.LicenseNo)
	if email == "" || fullName == "" || phone == "" || license == "" {
		return nil, fmt.Errorf("%w: email, full_name, phone, and license_no are required", errorsx.ErrInvalidArgument)
	}

	tempPassword := strings.TrimSpace(input.Password)
	generated := false
	if tempPassword == "" {
		tempPassword = randomPassword()
		generated = true
	}
	if len(tempPassword) < 8 {
		return nil, fmt.Errorf("%w: password must be at least 8 characters", errorsx.ErrInvalidArgument)
	}

	hash, err := helpers.HashPassword(tempPassword)
	if err != nil {
		return nil, err
	}

	user, err := s.users.CreateUser(ctx, usersvc.CreateUserInput{
		Email:    email,
		FullName: fullName,
		Phone:    phone,
		Role:     usermodel.RoleDriver,
		Status:   "active",
	})
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if err := s.creds.CreateCredential(ctx, &authmodel.Credential{
		ID:           uuid.NewString(),
		UserID:       user.ID,
		PasswordHash: hash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}); err != nil {
		return nil, err
	}

	if _, err := s.drivers.CreateDriverProfile(ctx, user.ID, license, phone); err != nil {
		return nil, err
	}

	result := &RegisterDriverResult{User: user}
	if generated {
		result.TemporaryPassword = tempPassword
	}
	return result, nil
}

func randomPassword() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "Drv-" + hex.EncodeToString(b)
}
