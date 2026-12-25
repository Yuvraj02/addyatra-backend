package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/addyatra/backend/internal/modules/auth/helpers"
	"github.com/addyatra/backend/pkg/errorsx"
)

type LoginInput struct {
	Email    string
	Password string
}

type LoginResult struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	FullName    string    `json:"full_name"`
	AccessToken string    `json:"access_token"`
	ExpiresAt   time.Time `json:"expires_at"`
}

func (s *Service) Login(ctx context.Context, input LoginInput) (*LoginResult, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	if email == "" || input.Password == "" {
		return nil, fmt.Errorf("%w: email and password are required", errorsx.ErrInvalidArgument)
	}

	user, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		if err == errorsx.ErrNotFound {
			return nil, errorsx.ErrUnauthenticated
		}
		return nil, err
	}
	if user.Status != "active" {
		return nil, errorsx.ErrPermissionDenied
	}

	cred, err := s.creds.GetByUserID(ctx, user.ID)
	if err != nil {
		return nil, errorsx.ErrUnauthenticated
	}
	if err := helpers.ComparePassword(cred.PasswordHash, input.Password); err != nil {
		return nil, errorsx.ErrUnauthenticated
	}

	// Role always comes from persisted user record.
	token, expires, err := s.tokens.IssueAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		UserID:      user.ID,
		Email:       user.Email,
		Role:        string(user.Role),
		FullName:    user.FullName,
		AccessToken: token,
		ExpiresAt:   expires,
	}, nil
}
