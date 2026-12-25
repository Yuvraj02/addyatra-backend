package service

import (
	"testing"
	"time"
)

func TestTokenRoundTrip(t *testing.T) {
	tokens := NewTokenService("test-secret-at-least-16", time.Hour)
	signed, expires, err := tokens.IssueAccessToken("user-1", "a@example.com", "CUSTOMER")
	if err != nil {
		t.Fatalf("IssueAccessToken: %v", err)
	}
	if signed == "" {
		t.Fatal("expected token")
	}
	if expires.Before(time.Now()) {
		t.Fatal("expected future expiry")
	}

	claims, err := tokens.ParseAccessToken(signed)
	if err != nil {
		t.Fatalf("ParseAccessToken: %v", err)
	}
	if claims.UserID != "user-1" || claims.Email != "a@example.com" || claims.Role != "CUSTOMER" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestTokenRejectsGarbage(t *testing.T) {
	tokens := NewTokenService("test-secret-at-least-16", time.Hour)
	if _, err := tokens.ParseAccessToken("not-a-token"); err == nil {
		t.Fatal("expected error")
	}
}
