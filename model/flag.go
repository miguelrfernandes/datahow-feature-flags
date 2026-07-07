// Package model defines the data types for feature flags.
package model

import (
	"errors"
	"time"
	"unicode"
)

// FeatureFlag represents a feature flag with optional per-user overrides.
type FeatureFlag struct {
	Key           string          `json:"key"`
	Name          string          `json:"name"`
	Enabled       bool            `json:"enabled"`
	UserOverrides map[string]bool `json:"user_overrides,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// CreateFlagRequest is the payload for creating a new feature flag.
type CreateFlagRequest struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

// SetEnabledRequest is the payload for toggling a flag or user override.
type SetEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

// EvaluationResult is the response when evaluating a flag for a user.
type EvaluationResult struct {
	Key     string `json:"key"`
	UserID  string `json:"user_id"`
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason"` // "global" or "user_override"
}

// Validate checks that a CreateFlagRequest has valid fields.
func (r CreateFlagRequest) Validate() error {
	if r.Key == "" {
		return errors.New("key is required")
	}
	if r.Name == "" {
		return errors.New("name is required")
	}
	for _, c := range r.Key {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '-' && c != '_' {
			return errors.New("key must contain only letters, digits, hyphens, and underscores")
		}
	}
	return nil
}
