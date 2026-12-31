package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"dandai/internal/config"
	"dandai/internal/orchestrator"
	"dandai/internal/store"

	"github.com/stretchr/testify/assert"
)

func TestRouter_listSessions(t *testing.T) {
	gs := store.NewGameStore()
	preset := &config.Config{}
	sm := orchestrator.NewManager(gs, nil, preset)
	r := NewRouter(sm, gs, preset)

	req, err := http.NewRequest(http.MethodGet, "/api/sessions", nil)
	assert.NoError(t, err)

	rec := &mockResponseWriter{header: make(http.Header)}
	r.ServeHTTP(rec, req)

	// Should return 200 with a JSON array (empty or not).
	assert.Equal(t, http.StatusOK, rec.status)
	assert.Contains(t, rec.header.Get("Content-Type"), "application/json")

	var ids []string
	err = json.Unmarshal(rec.body, &ids)
	assert.NoError(t, err)
}

func TestRouter_createSession_invalidBody(t *testing.T) {
	gs := store.NewGameStore()
	preset := &config.Config{}
	sm := orchestrator.NewManager(gs, nil, preset)
	r := NewRouter(sm, gs, preset)

	req, err := http.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader([]byte("not json")))
	assert.NoError(t, err)

	rec := &mockResponseWriter{header: make(http.Header)}
	r.ServeHTTP(rec, req)

	// Should return 400 Bad Request.
	assert.Equal(t, http.StatusBadRequest, rec.status)
}

func TestRouter_createSession_validBody(t *testing.T) {
	gs := store.NewGameStore()
	preset := &config.Config{}
	sm := orchestrator.NewManager(gs, nil, preset)
	r := NewRouter(sm, gs, preset)

	body := map[string]string{
		"title":       "Test Game",
		"preset_path": "/dev/null",
	}
	payload, err := json.Marshal(body)
	assert.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(payload))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	rec := &mockResponseWriter{header: make(http.Header)}
	r.ServeHTTP(rec, req)

	// Should return 201 Created.
	assert.Equal(t, http.StatusCreated, rec.status)
	assert.Contains(t, rec.header.Get("Content-Type"), "application/json")

	// Verify response body contains the session ID from the stub.
	var session map[string]interface{}
	err = json.Unmarshal(rec.body, &session)
	assert.NoError(t, err)
	assert.Equal(t, "stub-session-id", session["id"])
}
