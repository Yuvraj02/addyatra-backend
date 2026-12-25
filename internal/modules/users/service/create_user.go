package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/pkg/errorsx"
)

// CreateUserInput creates a users.users row.
type CreateUserInput struct {
	Email    string
	FullName string
	Phone    string
	Role     model.Role
	Status   string
	IsDemo   bool
}

func (s *Service) CreateUser(ctx context.Context, input CreateUserInput) (*model.User, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	fullName := strings.TrimSpace(input.FullName)
	if email == "" || fullName == "" {
		return nil, fmt.Errorf("%w: email and full_name are required", errorsx.ErrInvalidArgument)
	}
	if !input.Role.Valid() {
		return nil, fmt.Errorf("%w: invalid role", errorsx.ErrInvalidArgument)
	}
	status := input.Status
	if status == "" {
		status = "active"
	}

	if _, err := s.repo.GetByEmail(ctx, email); err == nil {
		return nil, fmt.Errorf("%w: email already registered", errorsx.ErrConflict)
	} else if err != errorsx.ErrNotFound {
		return nil, err
	}

	now := time.Now().UTC()
	user := &model.User{
		ID:        uuid.NewString(),
		Email:     email,
		FullName:  fullName,
		Phone:     strings.TrimSpace(input.Phone),
		Role:      input.Role,
		Status:    status,
		IsDemo:    input.IsDemo,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}
