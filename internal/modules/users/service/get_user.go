package service

import (
	"context"

	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/pkg/errorsx"
)

func (s *Service) GetUser(ctx context.Context, userID string) (*model.User, error) {
	if userID == "" {
		return nil, errorsx.ErrInvalidArgument
	}
	return s.repo.GetByID(ctx, userID)
}
