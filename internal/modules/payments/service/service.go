package service

import "github.com/addyatra/backend/internal/modules/payments/repository"

type Service struct{ repo *repository.Repository }

func New(repo *repository.Repository) *Service { return &Service{repo: repo} }
