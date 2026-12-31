package api

import (
	"net/http"
	"testing"

	"dandai/internal/config"
	"dandai/internal/orchestrator"
	"dandai/internal/store"

	"github.com/stretchr/testify/assert"
)

func TestSetupMiddlewares_doesNotPanic(t *testing.T) {
	gs := store.NewGameStore()
	preset := &config.Config{}
	sm := orchestrator.NewManager(gs, nil, preset)

	r := NewRouter(sm, gs, preset)

	req, err := http.NewRequest(http.MethodGet, "/api/sessions", nil)
	assert.NoError(t, err)

	rec := &mockResponseWriter{header: make(http.Header)}
	// Should not panic even if middleware runs
	r.ServeHTTP(rec, req)

	assert.NotNil(t, rec.header)
}
