package repository

import (
	"context"

	"github.com/addyatra/backend/internal/modules/businesses/model"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, business *model.Business) error {
	return r.db.WithContext(ctx).Create(business).Error
}

func (r *Repository) List(ctx context.Context, limit int) ([]model.Business, error) {
	if limit <= 0 {
		limit = 200
	}
	var items []model.Business
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}

func (r *Repository) ListByOwner(ctx context.Context, ownerUserID string, limit int) ([]model.Business, error) {
	if limit <= 0 {
		limit = 200
	}
	var items []model.Business
	err := r.db.WithContext(ctx).
		Where("owner_user_id = ?", ownerUserID).
		Order("created_at DESC").
		Limit(limit).
		Find(&items).Error
	return items, err
}
