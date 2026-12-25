package repository

import (
	"context"

	"github.com/addyatra/backend/internal/modules/bookings/model"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, booking *model.Booking) error {
	return r.db.WithContext(ctx).Create(booking).Error
}

func (r *Repository) List(ctx context.Context, limit int) ([]model.Booking, error) {
	if limit <= 0 {
		limit = 500
	}
	var items []model.Booking
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}
