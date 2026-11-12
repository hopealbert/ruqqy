package auth

import (
	"testing"
	"time"
)

func TestSignAndVerifyRoundTrip(t *testing.T) {
	claims := Claims{
		Sub:      "user-1",
		Role:     "ADMIN",
		Staff:    true,
		Enrolled: []string{"go-backend-development"},
		Exp:      time.Now().Add(15 * time.Minute).Unix(),
	}
	token, err := SignHS256(claims, "test-secret")
	if err != nil {
		t.Fatalf("SignHS256: %v", err)
	}
	got, err := VerifyHS256(token, "test-secret")
	if err != nil {
		t.Fatalf("VerifyHS256: %v", err)
	}
	if got.Sub != claims.Sub || got.Role != claims.Role || !got.Staff || len(got.Enrolled) != 1 || got.Enrolled[0] != "go-backend-development" {
		t.Fatalf("claims mismatch: %+v", got)
	}
}

func TestVerifyRejectsWrongSecret(t *testing.T) {
	token, err := SignHS256(Claims{Sub: "u", Exp: time.Now().Add(time.Minute).Unix()}, "secret-a")
	if err != nil {
		t.Fatalf("SignHS256: %v", err)
	}
	if _, err := VerifyHS256(token, "secret-b"); err != ErrInvalidToken {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestVerifyRejectsExpired(t *testing.T) {
	token, err := SignHS256(Claims{Sub: "u", Exp: time.Now().Add(-time.Minute).Unix()}, "secret")
	if err != nil {
		t.Fatalf("SignHS256: %v", err)
	}
	if _, err := VerifyHS256(token, "secret"); err != ErrExpiredToken {
		t.Fatalf("expected ErrExpiredToken, got %v", err)
	}
}
