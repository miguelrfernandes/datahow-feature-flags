package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/miguelrfernandes/datahow-feature-flags/handler"
	"github.com/miguelrfernandes/datahow-feature-flags/model"
	"github.com/miguelrfernandes/datahow-feature-flags/service"
	"github.com/miguelrfernandes/datahow-feature-flags/store"
)

func setupServer() *http.ServeMux {
	s := store.NewMemoryStore()
	svc := service.NewFlagService(s)
	h := handler.NewFlagHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return mux
}

func doRequest(mux *http.ServeMux, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf) //nolint:noctx // NewRequestWithContext requires go1.23
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func TestCreateFlag(t *testing.T) {
	mux := setupServer()

	w := doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key:     "new-dashboard",
		Name:    "New Dashboard",
		Enabled: false,
	})

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var flag model.FeatureFlag
	_ = json.NewDecoder(w.Body).Decode(&flag)
	if flag.Key != "new-dashboard" {
		t.Errorf("expected key 'new-dashboard', got %q", flag.Key)
	}
}

func TestCreateFlag_Duplicate(t *testing.T) {
	mux := setupServer()

	doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key: "dup", Name: "Dup",
	})
	w := doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key: "dup", Name: "Dup Again",
	})

	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestCreateFlag_InvalidBody(t *testing.T) {
	mux := setupServer()

	req := httptest.NewRequest("POST", "/flags", bytes.NewBufferString("not json")) //nolint:noctx // NewRequestWithContext requires go1.23
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGetFlag(t *testing.T) {
	mux := setupServer()

	doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key: "feat", Name: "Feature",
	})

	w := doRequest(mux, "GET", "/flags/feat", nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var flag model.FeatureFlag
	_ = json.NewDecoder(w.Body).Decode(&flag)
	if flag.Key != "feat" {
		t.Errorf("expected key 'feat', got %q", flag.Key)
	}
}

func TestGetFlag_NotFound(t *testing.T) {
	mux := setupServer()

	w := doRequest(mux, "GET", "/flags/missing", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestListFlags(t *testing.T) {
	mux := setupServer()

	doRequest(mux, "POST", "/flags", model.CreateFlagRequest{Key: "a", Name: "A"})
	doRequest(mux, "POST", "/flags", model.CreateFlagRequest{Key: "b", Name: "B"})

	w := doRequest(mux, "GET", "/flags", nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var flags []model.FeatureFlag
	_ = json.NewDecoder(w.Body).Decode(&flags)
	if len(flags) != 2 {
		t.Errorf("expected 2 flags, got %d", len(flags))
	}
}

func TestSetGlobal(t *testing.T) {
	mux := setupServer()

	doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key: "toggle", Name: "Toggle", Enabled: false,
	})

	w := doRequest(mux, "PUT", "/flags/toggle/global", model.SetEnabledRequest{Enabled: true})
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var flag model.FeatureFlag
	_ = json.NewDecoder(w.Body).Decode(&flag)
	if !flag.Enabled {
		t.Error("expected flag to be enabled")
	}
}

func TestSetGlobal_NotFound(t *testing.T) {
	mux := setupServer()

	w := doRequest(mux, "PUT", "/flags/missing/global", model.SetEnabledRequest{Enabled: true})
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestSetUserOverride(t *testing.T) {
	mux := setupServer()

	doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key: "feat", Name: "Feature", Enabled: false,
	})

	w := doRequest(mux, "PUT", "/flags/feat/users/alice", model.SetEnabledRequest{Enabled: true})
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var flag model.FeatureFlag
	_ = json.NewDecoder(w.Body).Decode(&flag)
	if !flag.UserOverrides["alice"] {
		t.Error("expected alice override to be true")
	}
}

func TestRemoveUserOverride(t *testing.T) {
	mux := setupServer()

	doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key: "feat", Name: "Feature", Enabled: false,
	})
	doRequest(mux, "PUT", "/flags/feat/users/alice", model.SetEnabledRequest{Enabled: true})

	w := doRequest(mux, "DELETE", "/flags/feat/users/alice", nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var flag model.FeatureFlag
	_ = json.NewDecoder(w.Body).Decode(&flag)
	if _, exists := flag.UserOverrides["alice"]; exists {
		t.Error("expected alice override to be removed")
	}
}

func TestEvaluate_GlobalState(t *testing.T) {
	mux := setupServer()

	doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key: "feat", Name: "Feature", Enabled: true,
	})

	w := doRequest(mux, "GET", "/flags/feat/evaluate/bob", nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var result model.EvaluationResult
	_ = json.NewDecoder(w.Body).Decode(&result)
	if !result.Enabled {
		t.Error("expected enabled=true")
	}
	if result.Reason != "global" {
		t.Errorf("expected reason 'global', got %q", result.Reason)
	}
}

func TestEvaluate_UserOverride(t *testing.T) {
	mux := setupServer()

	doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key: "feat", Name: "Feature", Enabled: true,
	})
	doRequest(mux, "PUT", "/flags/feat/users/alice", model.SetEnabledRequest{Enabled: false})

	w := doRequest(mux, "GET", "/flags/feat/evaluate/alice", nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var result model.EvaluationResult
	_ = json.NewDecoder(w.Body).Decode(&result)
	if result.Enabled {
		t.Error("expected enabled=false from user override")
	}
	if result.Reason != "user_override" {
		t.Errorf("expected reason 'user_override', got %q", result.Reason)
	}
}

func TestEvaluate_NotFound(t *testing.T) {
	mux := setupServer()

	w := doRequest(mux, "GET", "/flags/missing/evaluate/alice", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

// TestFullWorkflow tests the complete lifecycle of a feature flag.
func TestFullWorkflow(t *testing.T) {
	mux := setupServer()

	// 1. Create a flag (disabled globally)
	w := doRequest(mux, "POST", "/flags", model.CreateFlagRequest{
		Key: "dark-mode", Name: "Dark Mode", Enabled: false,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("Create: expected 201, got %d", w.Code)
	}

	// 2. Evaluate for alice: should be disabled (global)
	w = doRequest(mux, "GET", "/flags/dark-mode/evaluate/alice", nil)
	var result model.EvaluationResult
	_ = json.NewDecoder(w.Body).Decode(&result)
	if result.Enabled || result.Reason != "global" {
		t.Errorf("Step 2: expected disabled/global, got enabled=%v reason=%s", result.Enabled, result.Reason)
	}

	// 3. Enable for alice specifically
	doRequest(mux, "PUT", "/flags/dark-mode/users/alice", model.SetEnabledRequest{Enabled: true})

	// 4. Evaluate for alice: should be enabled (user_override)
	w = doRequest(mux, "GET", "/flags/dark-mode/evaluate/alice", nil)
	_ = json.NewDecoder(w.Body).Decode(&result)
	if !result.Enabled || result.Reason != "user_override" {
		t.Errorf("Step 4: expected enabled/user_override, got enabled=%v reason=%s", result.Enabled, result.Reason)
	}

	// 5. Evaluate for bob: should still be disabled (global)
	w = doRequest(mux, "GET", "/flags/dark-mode/evaluate/bob", nil)
	_ = json.NewDecoder(w.Body).Decode(&result)
	if result.Enabled || result.Reason != "global" {
		t.Errorf("Step 5: expected disabled/global, got enabled=%v reason=%s", result.Enabled, result.Reason)
	}

	// 6. Enable globally
	doRequest(mux, "PUT", "/flags/dark-mode/global", model.SetEnabledRequest{Enabled: true})

	// 7. Evaluate for bob: should now be enabled (global)
	w = doRequest(mux, "GET", "/flags/dark-mode/evaluate/bob", nil)
	_ = json.NewDecoder(w.Body).Decode(&result)
	if !result.Enabled || result.Reason != "global" {
		t.Errorf("Step 7: expected enabled/global, got enabled=%v reason=%s", result.Enabled, result.Reason)
	}

	// 8. Alice still gets user_override
	w = doRequest(mux, "GET", "/flags/dark-mode/evaluate/alice", nil)
	_ = json.NewDecoder(w.Body).Decode(&result)
	if !result.Enabled || result.Reason != "user_override" {
		t.Errorf("Step 8: expected enabled/user_override, got enabled=%v reason=%s", result.Enabled, result.Reason)
	}

	// 9. Remove alice's override
	doRequest(mux, "DELETE", "/flags/dark-mode/users/alice", nil)

	// 10. Alice now gets global state
	w = doRequest(mux, "GET", "/flags/dark-mode/evaluate/alice", nil)
	_ = json.NewDecoder(w.Body).Decode(&result)
	if !result.Enabled || result.Reason != "global" {
		t.Errorf("Step 10: expected enabled/global, got enabled=%v reason=%s", result.Enabled, result.Reason)
	}
}
