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

func mustCreateFlag(t *testing.T, svc *service.FlagService, req model.CreateFlagRequest) {
	t.Helper()
	if _, err := svc.Create(req); err != nil {
		t.Fatalf("setup: Create failed: %v", err)
	}
}

func TestCreate(t *testing.T) {
	testCases := map[string]struct {
		request     model.CreateFlagRequest
		expectError bool
	}{
		"success: valid flag": {
			request:     model.CreateFlagRequest{Key: "new-dashboard", Name: "New Dashboard", Enabled: false},
			expectError: false,
		},
		"failure: empty key": {
			request:     model.CreateFlagRequest{Key: "", Name: "No Key"},
			expectError: true,
		},
		"failure: empty name": {
			request:     model.CreateFlagRequest{Key: "valid-key", Name: ""},
			expectError: true,
		},
		"failure: invalid key characters": {
			request:     model.CreateFlagRequest{Key: "has spaces", Name: "Bad Key"},
			expectError: true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// given
			svc := setup()

			// when
			flag, err := svc.Create(tc.request)

			// then
			if tc.expectError {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flag.Key != tc.request.Key {
				t.Errorf("expected key %q, got %q", tc.request.Key, flag.Key)
			}
		})
	}
}

func TestCreate_Duplicate(t *testing.T) {
	// given
	svc := setup()
	mustCreateFlag(t, svc, model.CreateFlagRequest{Key: "dup", Name: "Dup"})

	// when
	_, err := svc.Create(model.CreateFlagRequest{Key: "dup", Name: "Dup Again"})

	// then
	if err == nil {
		t.Error("expected error for duplicate key")
	}
}

func TestSetGlobal(t *testing.T) {
	testCases := map[string]struct {
		key         string
		enabled     bool
		expectError bool
	}{
		"success: enable existing flag": {
			key: "toggle", enabled: true, expectError: false,
		},
		"failure: flag not found": {
			key: "missing", enabled: true, expectError: true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// given
			svc := setup()
			if tc.key == "toggle" {
				mustCreateFlag(t, svc, model.CreateFlagRequest{Key: "toggle", Name: "Toggle", Enabled: false})
			}

			// when
			flag, err := svc.SetGlobal(tc.key, tc.enabled)

			// then
			if tc.expectError {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flag.Enabled != tc.enabled {
				t.Errorf("expected enabled=%v, got %v", tc.enabled, flag.Enabled)
			}
		})
	}
}

func TestSetUserOverride(t *testing.T) {
	// given
	svc := setup()
	mustCreateFlag(t, svc, model.CreateFlagRequest{Key: "feat", Name: "Feature", Enabled: false})

	// when
	flag, err := svc.SetUserOverride("feat", "alice", true)

	// then
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !flag.UserOverrides["alice"] {
		t.Error("expected alice override to be true")
	}
}

func TestRemoveUserOverride(t *testing.T) {
	// given
	svc := setup()
	mustCreateFlag(t, svc, model.CreateFlagRequest{Key: "feat", Name: "Feature", Enabled: false})
	if _, err := svc.SetUserOverride("feat", "alice", true); err != nil {
		t.Fatalf("setup: SetUserOverride failed: %v", err)
	}

	// when
	flag, err := svc.RemoveUserOverride("feat", "alice")

	// then
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, exists := flag.UserOverrides["alice"]; exists {
		t.Error("expected alice override to be removed")
	}
}

func TestEvaluate(t *testing.T) {
	testCases := map[string]struct {
		globalEnabled bool
		userOverride  *bool // nil means no override set
		overrideUser  string
		evaluateUser  string
		expectEnabled bool
		expectReason  string
	}{
		"global only: flag enabled, no override": {
			globalEnabled: true,
			evaluateUser:  "bob",
			expectEnabled: true,
			expectReason:  "global",
		},
		"global only: flag disabled, no override": {
			globalEnabled: false,
			evaluateUser:  "bob",
			expectEnabled: false,
			expectReason:  "global",
		},
		"user override takes precedence: global=true, user=false": {
			globalEnabled: true,
			userOverride:  boolPtr(false),
			overrideUser:  "alice",
			evaluateUser:  "alice",
			expectEnabled: false,
			expectReason:  "user_override",
		},
		"user override takes precedence: global=false, user=true": {
			globalEnabled: false,
			userOverride:  boolPtr(true),
			overrideUser:  "alice",
			evaluateUser:  "alice",
			expectEnabled: true,
			expectReason:  "user_override",
		},
		"user without override gets global state": {
			globalEnabled: false,
			userOverride:  boolPtr(true),
			overrideUser:  "alice",
			evaluateUser:  "bob",
			expectEnabled: false,
			expectReason:  "global",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// given
			svc := setup()
			mustCreateFlag(t, svc, model.CreateFlagRequest{Key: "feat", Name: "Feature", Enabled: tc.globalEnabled})
			if tc.userOverride != nil {
				if _, err := svc.SetUserOverride("feat", tc.overrideUser, *tc.userOverride); err != nil {
					t.Fatalf("setup: SetUserOverride failed: %v", err)
				}
			}

			// when
			result, err := svc.Evaluate("feat", tc.evaluateUser)

			// then
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Enabled != tc.expectEnabled {
				t.Errorf("expected enabled=%v, got %v", tc.expectEnabled, result.Enabled)
			}
			if result.Reason != tc.expectReason {
				t.Errorf("expected reason %q, got %q", tc.expectReason, result.Reason)
			}
		})
	}
}

func TestEvaluate_NotFound(t *testing.T) {
	// given
	svc := setup()

	// when
	_, err := svc.Evaluate("missing", "alice")

	// then
	if err == nil {
		t.Error("expected error for missing flag")
	}
}

func boolPtr(b bool) *bool {
	return &b
}
