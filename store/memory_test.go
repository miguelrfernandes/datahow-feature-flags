package store_test

import (
	"errors"
	"testing"
	"time"

	"github.com/miguelrfernandes/datahow-feature-flags/model"
	"github.com/miguelrfernandes/datahow-feature-flags/store"
)

func newTestFlag(key string) model.FeatureFlag {
	now := time.Now().UTC()
	return model.FeatureFlag{
		Key:           key,
		Name:          "Test Flag",
		Enabled:       false,
		UserOverrides: make(map[string]bool),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func mustCreate(t *testing.T, s *store.MemoryStore, flag model.FeatureFlag) {
	t.Helper()
	if err := s.Create(flag); err != nil {
		t.Fatalf("setup: Create failed: %v", err)
	}
}

func TestMemoryStore_CreateAndGet(t *testing.T) {
	s := store.NewMemoryStore()
	flag := newTestFlag("test-flag")

	if err := s.Create(flag); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	got, err := s.Get("test-flag")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Key != "test-flag" {
		t.Errorf("expected key 'test-flag', got %q", got.Key)
	}
}

func TestMemoryStore_CreateDuplicate(t *testing.T) {
	s := store.NewMemoryStore()
	flag := newTestFlag("dup")

	if err := s.Create(flag); err != nil {
		t.Fatalf("first Create failed: %v", err)
	}
	if err := s.Create(flag); !errors.Is(err, store.ErrAlreadyExists) {
		t.Errorf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestMemoryStore_GetNotFound(t *testing.T) {
	s := store.NewMemoryStore()

	_, err := s.Get("nonexistent")
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryStore_Update(t *testing.T) {
	s := store.NewMemoryStore()
	flag := newTestFlag("update-me")
	mustCreate(t, s, flag)

	flag.Enabled = true
	if err := s.Update(flag); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	got, err := s.Get("update-me")
	if err != nil {
		t.Fatalf("Get after update failed: %v", err)
	}
	if !got.Enabled {
		t.Error("expected flag to be enabled after update")
	}
}

func TestMemoryStore_UpdateNotFound(t *testing.T) {
	s := store.NewMemoryStore()
	flag := newTestFlag("ghost")

	if err := s.Update(flag); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryStore_Delete(t *testing.T) {
	s := store.NewMemoryStore()
	flag := newTestFlag("delete-me")
	mustCreate(t, s, flag)

	if err := s.Delete("delete-me"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err := s.Get("delete-me")
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestMemoryStore_DeleteNotFound(t *testing.T) {
	s := store.NewMemoryStore()

	if err := s.Delete("ghost"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryStore_List(t *testing.T) {
	s := store.NewMemoryStore()
	mustCreate(t, s, newTestFlag("a"))
	mustCreate(t, s, newTestFlag("b"))
	mustCreate(t, s, newTestFlag("c"))

	flags := s.List()
	if len(flags) != 3 {
		t.Errorf("expected 3 flags, got %d", len(flags))
	}
}

func TestMemoryStore_ListEmpty(t *testing.T) {
	s := store.NewMemoryStore()

	flags := s.List()
	if len(flags) != 0 {
		t.Errorf("expected 0 flags, got %d", len(flags))
	}
}
