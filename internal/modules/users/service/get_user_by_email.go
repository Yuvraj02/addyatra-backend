package service

import (
	"context"
	"strings"

	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/pkg/errorsx"
)

func (s *Service) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil, errorsx.ErrInvalidArgument
	}
	return s.repo.GetByEmail(ctx, email)
}
