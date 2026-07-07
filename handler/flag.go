// Package handler provides HTTP endpoints for managing feature flags.
package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/miguelrfernandes/datahow-feature-flags/model"
	"github.com/miguelrfernandes/datahow-feature-flags/service"
	"github.com/miguelrfernandes/datahow-feature-flags/store"
)

// FlagHandler handles HTTP requests for feature flag operations.
type FlagHandler struct {
	service *service.FlagService
}

// NewFlagHandler creates a new FlagHandler.
func NewFlagHandler(svc *service.FlagService) *FlagHandler {
	return &FlagHandler{service: svc}
}

// RegisterRoutes registers all feature flag routes on the given mux.
func (h *FlagHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /flags", h.Create)
	mux.HandleFunc("GET /flags", h.List)
	mux.HandleFunc("GET /flags/{key}", h.Get)
	mux.HandleFunc("PUT /flags/{key}/global", h.SetGlobal)
	mux.HandleFunc("PUT /flags/{key}/users/{userID}", h.SetUserOverride)
	mux.HandleFunc("DELETE /flags/{key}/users/{userID}", h.RemoveUserOverride)
	mux.HandleFunc("GET /flags/{key}/evaluate/{userID}", h.Evaluate)
}

// Create handles POST /flags
func (h *FlagHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateFlagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	flag, err := h.service.Create(req)
	if err != nil {
		if errors.Is(err, store.ErrAlreadyExists) {
			writeError(w, http.StatusConflict, "flag with this key already exists")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, flag)
}

// List handles GET /flags
func (h *FlagHandler) List(w http.ResponseWriter, _ *http.Request) {
	flags := h.service.List()
	writeJSON(w, http.StatusOK, flags)
}

// Get handles GET /flags/{key}
func (h *FlagHandler) Get(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	flag, err := h.service.Get(key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "flag not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, flag)
}

// SetGlobal handles PUT /flags/{key}/global
func (h *FlagHandler) SetGlobal(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	var req model.SetEnabledRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	flag, err := h.service.SetGlobal(key, req.Enabled)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "flag not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, flag)
}

// SetUserOverride handles PUT /flags/{key}/users/{userID}
func (h *FlagHandler) SetUserOverride(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	userID := r.PathValue("userID")

	var req model.SetEnabledRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	flag, err := h.service.SetUserOverride(key, userID, req.Enabled)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "flag not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, flag)
}

// RemoveUserOverride handles DELETE /flags/{key}/users/{userID}
func (h *FlagHandler) RemoveUserOverride(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	userID := r.PathValue("userID")

	flag, err := h.service.RemoveUserOverride(key, userID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "flag not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, flag)
}

// Evaluate handles GET /flags/{key}/evaluate/{userID}
func (h *FlagHandler) Evaluate(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	userID := r.PathValue("userID")

	result, err := h.service.Evaluate(key, userID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "flag not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// writeJSON serializes v as JSON and writes it with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
