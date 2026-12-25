package repository

import (
	"context"
	"errors"

	"github.com/addyatra/backend/internal/modules/auth/model"
	"github.com/addyatra/backend/pkg/errorsx"
	"gorm.io/gorm"
)

// Repository persists auth credentials.
type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateCredential(ctx context.Context, cred *model.Credential) error {
	return r.db.WithContext(ctx).Create(cred).Error
}

func (r *Repository) GetByUserID(ctx context.Context, userID string) (*model.Credential, error) {
	var cred model.Credential
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&cred).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorsx.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &cred, nil
}
