package helpers

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/addyatra/backend/pkg/errorsx"
)

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("%w: hash password", errorsx.ErrInternal)
	}
	return string(hash), nil
}

func ComparePassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
