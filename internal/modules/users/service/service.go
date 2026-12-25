package service

import "github.com/addyatra/backend/internal/modules/users/repository"

// Service holds users use cases. Each operation lives in its own file.
type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}
