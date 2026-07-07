// Package service contains the business logic for feature flag operations.
package service

import (
	"time"

	"github.com/miguelrfernandes/datahow-feature-flags/model"
	"github.com/miguelrfernandes/datahow-feature-flags/store"
)

// FlagService contains the business logic for feature flag operations.
type FlagService struct {
	store store.Store
}

// NewFlagService creates a new FlagService with the given store.
func NewFlagService(s store.Store) *FlagService {
	return &FlagService{store: s}
}

// Create validates and persists a new feature flag.
func (s *FlagService) Create(req model.CreateFlagRequest) (model.FeatureFlag, error) {
	if err := req.Validate(); err != nil {
		return model.FeatureFlag{}, err
	}

	now := time.Now().UTC()
	flag := model.FeatureFlag{
		Key:           req.Key,
		Name:          req.Name,
		Enabled:       req.Enabled,
		UserOverrides: make(map[string]bool),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.store.Create(flag); err != nil {
		return model.FeatureFlag{}, err
	}
	return flag, nil
}

// Get retrieves a feature flag by key.
func (s *FlagService) Get(key string) (model.FeatureFlag, error) {
	return s.store.Get(key)
}

// List returns all feature flags.
func (s *FlagService) List() []model.FeatureFlag {
	return s.store.List()
}

// SetGlobal sets the global enabled/disabled state of a flag.
func (s *FlagService) SetGlobal(key string, enabled bool) (model.FeatureFlag, error) {
	flag, err := s.store.Get(key)
	if err != nil {
		return model.FeatureFlag{}, err
	}

	flag.Enabled = enabled
	flag.UpdatedAt = time.Now().UTC()

	if err := s.store.Update(flag); err != nil {
		return model.FeatureFlag{}, err
	}
	return flag, nil
}

// SetUserOverride sets a per-user override for a flag.
func (s *FlagService) SetUserOverride(key, userID string, enabled bool) (model.FeatureFlag, error) {
	flag, err := s.store.Get(key)
	if err != nil {
		return model.FeatureFlag{}, err
	}

	if flag.UserOverrides == nil {
		flag.UserOverrides = make(map[string]bool)
	}
	flag.UserOverrides[userID] = enabled
	flag.UpdatedAt = time.Now().UTC()

	if err := s.store.Update(flag); err != nil {
		return model.FeatureFlag{}, err
	}
	return flag, nil
}

// RemoveUserOverride removes a per-user override, falling back to the global state.
func (s *FlagService) RemoveUserOverride(key, userID string) (model.FeatureFlag, error) {
	flag, err := s.store.Get(key)
	if err != nil {
		return model.FeatureFlag{}, err
	}

	delete(flag.UserOverrides, userID)
	flag.UpdatedAt = time.Now().UTC()

	if err := s.store.Update(flag); err != nil {
		return model.FeatureFlag{}, err
	}
	return flag, nil
}

// Evaluate determines whether a flag is enabled for a specific user.
//
// Evaluation order:
//  1. If a user-level override exists, return it.
//  2. Otherwise, return the global enabled state.
func (s *FlagService) Evaluate(key, userID string) (model.EvaluationResult, error) {
	flag, err := s.store.Get(key)
	if err != nil {
		return model.EvaluationResult{}, err
	}

	if override, ok := flag.UserOverrides[userID]; ok {
		return model.EvaluationResult{
			Key:     key,
			UserID:  userID,
			Enabled: override,
			Reason:  "user_override",
		}, nil
	}

	return model.EvaluationResult{
		Key:     key,
		UserID:  userID,
		Enabled: flag.Enabled,
		Reason:  "global",
	}, nil
}
