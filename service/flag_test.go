package service_test

import (
	"testing"

	"github.com/miguelrfernandes/datahow-feature-flags/model"
	"github.com/miguelrfernandes/datahow-feature-flags/service"
	"github.com/miguelrfernandes/datahow-feature-flags/store"
)

func setup() *service.FlagService {
	return service.NewFlagService(store.NewMemoryStore())
}

func TestCreate_Valid(t *testing.T) {
	svc := setup()

	flag, err := svc.Create(model.CreateFlagRequest{
		Key:     "new-dashboard",
		Name:    "New Dashboard",
		Enabled: false,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if flag.Key != "new-dashboard" {
		t.Errorf("expected key 'new-dashboard', got %q", flag.Key)
	}
	if flag.Enabled {
		t.Error("expected flag to be disabled")
	}
}

func TestCreate_EmptyKey(t *testing.T) {
	svc := setup()

	_, err := svc.Create(model.CreateFlagRequest{
		Key:  "",
		Name: "No Key",
	})
	if err == nil {
		t.Error("expected validation error for empty key")
	}
}

func TestCreate_EmptyName(t *testing.T) {
	svc := setup()

	_, err := svc.Create(model.CreateFlagRequest{
		Key:  "valid-key",
		Name: "",
	})
	if err == nil {
		t.Error("expected validation error for empty name")
	}
}

func TestCreate_InvalidKeyChars(t *testing.T) {
	svc := setup()

	_, err := svc.Create(model.CreateFlagRequest{
		Key:  "has spaces",
		Name: "Bad Key",
	})
	if err == nil {
		t.Error("expected validation error for invalid key characters")
	}
}

func TestCreate_Duplicate(t *testing.T) {
	svc := setup()

	svc.Create(model.CreateFlagRequest{Key: "dup", Name: "Dup"})
	_, err := svc.Create(model.CreateFlagRequest{Key: "dup", Name: "Dup Again"})
	if err == nil {
		t.Error("expected error for duplicate key")
	}
}

func TestSetGlobal(t *testing.T) {
	svc := setup()
	svc.Create(model.CreateFlagRequest{Key: "toggle", Name: "Toggle", Enabled: false})

	flag, err := svc.SetGlobal("toggle", true)
	if err != nil {
		t.Fatalf("SetGlobal failed: %v", err)
	}
	if !flag.Enabled {
		t.Error("expected flag to be enabled")
	}
}

func TestSetGlobal_NotFound(t *testing.T) {
	svc := setup()

	_, err := svc.SetGlobal("missing", true)
	if err == nil {
		t.Error("expected error for missing flag")
	}
}

func TestSetUserOverride(t *testing.T) {
	svc := setup()
	svc.Create(model.CreateFlagRequest{Key: "feat", Name: "Feature", Enabled: false})

	flag, err := svc.SetUserOverride("feat", "alice", true)
	if err != nil {
		t.Fatalf("SetUserOverride failed: %v", err)
	}
	if !flag.UserOverrides["alice"] {
		t.Error("expected alice override to be true")
	}
}

func TestRemoveUserOverride(t *testing.T) {
	svc := setup()
	svc.Create(model.CreateFlagRequest{Key: "feat", Name: "Feature", Enabled: false})
	svc.SetUserOverride("feat", "alice", true)

	flag, err := svc.RemoveUserOverride("feat", "alice")
	if err != nil {
		t.Fatalf("RemoveUserOverride failed: %v", err)
	}
	if _, exists := flag.UserOverrides["alice"]; exists {
		t.Error("expected alice override to be removed")
	}
}

func TestEvaluate_GlobalOnly(t *testing.T) {
	svc := setup()
	svc.Create(model.CreateFlagRequest{Key: "feat", Name: "Feature", Enabled: true})

	result, err := svc.Evaluate("feat", "bob")
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	if !result.Enabled {
		t.Error("expected enabled=true from global state")
	}
	if result.Reason != "global" {
		t.Errorf("expected reason 'global', got %q", result.Reason)
	}
}

func TestEvaluate_UserOverrideTakesPrecedence(t *testing.T) {
	svc := setup()
	svc.Create(model.CreateFlagRequest{Key: "feat", Name: "Feature", Enabled: true})
	svc.SetUserOverride("feat", "alice", false)

	result, err := svc.Evaluate("feat", "alice")
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	if result.Enabled {
		t.Error("expected enabled=false from user override")
	}
	if result.Reason != "user_override" {
		t.Errorf("expected reason 'user_override', got %q", result.Reason)
	}
}

func TestEvaluate_UserWithoutOverrideGetsGlobal(t *testing.T) {
	svc := setup()
	svc.Create(model.CreateFlagRequest{Key: "feat", Name: "Feature", Enabled: false})
	svc.SetUserOverride("feat", "alice", true)

	// Bob has no override, should get global state (false)
	result, err := svc.Evaluate("feat", "bob")
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	if result.Enabled {
		t.Error("expected enabled=false from global state for user without override")
	}
	if result.Reason != "global" {
		t.Errorf("expected reason 'global', got %q", result.Reason)
	}
}

func TestEvaluate_NotFound(t *testing.T) {
	svc := setup()

	_, err := svc.Evaluate("missing", "alice")
	if err == nil {
		t.Error("expected error for missing flag")
	}
}
