package service

import (
	"time"

	authrepo "github.com/addyatra/backend/internal/modules/auth/repository"
	usersvc "github.com/addyatra/backend/internal/modules/users/service"
)

// Service holds auth use cases. Each operation lives in its own file.
type Service struct {
	creds   *authrepo.Repository
	users   *usersvc.Service
	tokens  *TokenService
	drivers DriverProfileCreator
}

func New(creds *authrepo.Repository, users *usersvc.Service, tokens *TokenService) *Service {
	return &Service{creds: creds, users: users, tokens: tokens}
}

// TokenService issues and parses access tokens.
type TokenService struct {
	secret []byte
	ttl    time.Duration
}

func NewTokenService(secret string, ttl time.Duration) *TokenService {
	return &TokenService{secret: []byte(secret), ttl: ttl}
}
