package store

import (
	"errors"

	"github.com/miguelrfernandes/datahow-feature-flags/model"
)

var (
	ErrNotFound      = errors.New("feature flag not found")
	ErrAlreadyExists = errors.New("feature flag already exists")
)

// Store defines the persistence interface for feature flags.
type Store interface {
	Create(flag model.FeatureFlag) error
	Get(key string) (model.FeatureFlag, error)
	List() []model.FeatureFlag
	Update(flag model.FeatureFlag) error
	Delete(key string) error
}
