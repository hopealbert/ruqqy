package main

import (
	"errors"
	"net/mail"
	"regexp"
	"unicode"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// ValidateEmail checks an email address. The error message is always the
// generic "invalid email" so callers never leak which part failed.
func ValidateEmail(s string) error {
	if len(s) == 0 || len(s) > 254 {
		return errors.New("invalid email")
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return errors.New("invalid email")
	}
	return nil
}

// ValidatePassword enforces the Phase 1 password rules: at least 8
// characters, at least one letter, at least one digit. The error names
// the first failing rule.
func ValidatePassword(s string) error {
	if len(s) < MinPasswordLength {
		return errors.New("password must be at least 8 characters")
	}
	var hasLetter, hasDigit bool
	for _, r := range s {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter {
		return errors.New("password must contain at least one letter")
	}
	if !hasDigit {
		return errors.New("password must contain at least one digit")
	}
	return nil
}

// ValidateUsername enforces 3-30 characters of letters, digits, hyphen
// or underscore.
func ValidateUsername(s string) error {
	if len(s) < MinUsernameLength || len(s) > MaxUsernameLength {
		return errors.New("username must be 3-30 characters")
	}
	if !usernamePattern.MatchString(s) {
		return errors.New("username may only contain letters, digits, hyphens and underscores")
	}
	return nil
}

// ValidateUUID checks the 8-4-4-4-12 hex UUID shape (no new dependency;
// the standard library has no UUID parser).
func ValidateUUID(s string) error {
	if len(s) != 36 {
		return errors.New("invalid UUID")
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return errors.New("invalid UUID")
			}
		default:
			if !isHexDigit(r) {
				return errors.New("invalid UUID")
			}
		}
	}
	return nil
}

func isHexDigit(r rune) bool {
	return (r >= '0' && r <= '9') ||
		(r >= 'a' && r <= 'f') ||
		(r >= 'A' && r <= 'F')
}
