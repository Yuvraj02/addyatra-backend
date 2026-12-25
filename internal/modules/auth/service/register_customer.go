package service

import (
	"context"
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

// RegisterCustomerInput is public customer registration. Role is never accepted.
type RegisterCustomerInput struct {
	Email    string
	Password string
	FullName string
	Phone    string
}

type RegisterCustomerResult struct {
	User        *usermodel.User `json:"user"`
	AccessToken string          `json:"access_token"`
	ExpiresAt   time.Time       `json:"expires_at"`
}

func (s *Service) RegisterCustomer(ctx context.Context, input RegisterCustomerInput) (*RegisterCustomerResult, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	fullName := strings.TrimSpace(input.FullName)
	phone := strings.TrimSpace(input.Phone)
	if email == "" || input.Password == "" || fullName == "" || phone == "" {
		return nil, fmt.Errorf("%w: email, password, full_name, and phone are required", errorsx.ErrInvalidArgument)
	}
	if len(input.Password) < 8 {
		return nil, fmt.Errorf("%w: password must be at least 8 characters", errorsx.ErrInvalidArgument)
	}

	hash, err := helpers.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.users.CreateUser(ctx, usersvc.CreateUserInput{
		Email:    email,
		FullName: fullName,
		Phone:    phone,
		Role:     usermodel.RoleCustomer,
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

	token, expires, err := s.tokens.IssueAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	return &RegisterCustomerResult{User: user, AccessToken: token, ExpiresAt: expires}, nil
}
