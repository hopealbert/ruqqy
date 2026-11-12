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

func TestSignAndVerifyRoundTripWithGrants(t *testing.T) {
	prog := "programme-uuid-1"
	claims := Claims{
		Sub:      "staff-1",
		Role:     "USER",
		Staff:    true,
		Enrolled: []string{},
		Grants: []Grant{
			{Permission: "MANAGE_COURSES", ProgrammeID: &prog},
			{Permission: "MANAGE_USERS", ProgrammeID: nil},
		},
		Exp: time.Now().Add(15 * time.Minute).Unix(),
	}
	token, err := SignHS256(claims, "test-secret")
	if err != nil {
		t.Fatalf("SignHS256: %v", err)
	}
	got, err := VerifyHS256(token, "test-secret")
	if err != nil {
		t.Fatalf("VerifyHS256: %v", err)
	}
	if len(got.Grants) != 2 {
		t.Fatalf("grants mismatch: %+v", got.Grants)
	}
	if got.Grants[0].Permission != "MANAGE_COURSES" || got.Grants[0].ProgrammeID == nil || *got.Grants[0].ProgrammeID != prog {
		t.Fatalf("scoped grant mismatch: %+v", got.Grants[0])
	}
	if got.Grants[1].Permission != "MANAGE_USERS" || got.Grants[1].ProgrammeID != nil {
		t.Fatalf("all-programmes grant mismatch: %+v", got.Grants[1])
	}
	// A token issued without grants verifies with a nil/empty grant list.
	plain, err := SignHS256(Claims{Sub: "u", Exp: time.Now().Add(time.Minute).Unix()}, "test-secret")
	if err != nil {
		t.Fatalf("SignHS256: %v", err)
	}
	gotPlain, err := VerifyHS256(plain, "test-secret")
	if err != nil {
		t.Fatalf("VerifyHS256: %v", err)
	}
	if len(gotPlain.Grants) != 0 {
		t.Fatalf("expected no grants, got %+v", gotPlain.Grants)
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
