// Package config is a minimal 12-factor env loader shared by every
// Ruqqi Academy Go service. Secrets are read from the environment only
// and must never be written to logs.
package config

import (
	"os"
	"strconv"
)

// Get returns the value of env var key, or def when unset or empty.
func Get(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// MustGet returns the value of env var key and panics when it is unset
// or empty. Use for values a service cannot run without.
func MustGet(key string) string {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		panic("config: required environment variable " + key + " is not set")
	}
	return v
}

// GetInt returns the integer value of env var key, or def when unset,
// empty, or unparsable.
func GetInt(key string, def int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
