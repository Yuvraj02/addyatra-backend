package repository

import (
	"context"

	"github.com/addyatra/backend/internal/modules/advertisements/model"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, ad *model.Advertisement) error {
	return r.db.WithContext(ctx).Create(ad).Error
}

func (r *Repository) List(ctx context.Context, limit int) ([]model.Advertisement, error) {
	if limit <= 0 {
		limit = 50
	}
	var items []model.Advertisement
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}
