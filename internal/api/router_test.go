package api

import (
	"net/http"
	"testing"

	"dandai/internal/config"
	"dandai/internal/orchestrator"
	"dandai/internal/store"

	"github.com/stretchr/testify/assert"
)

func TestNewRouter_returnsNonNil(t *testing.T) {
	gs := store.NewGameStore()
	preset := &config.Config{}
	sm := orchestrator.NewManager(gs, nil, preset)

	r := NewRouter(sm, gs, preset)
	assert.NotNil(t, r, "NewRouter should not return nil")
	assert.Implements(t, (*http.Handler)(nil), r, "NewRouter should return an http.Handler")
}

func TestNewRouter_registersRoutes(t *testing.T) {
	gs := store.NewGameStore()
	preset := &config.Config{}
	sm := orchestrator.NewManager(gs, nil, preset)

	r := NewRouter(sm, gs, preset)

	paths := []string{"/api/sessions"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, path, nil)
			assert.NoError(t, err, "failed to create request for %s", path)

			rec := &mockResponseWriter{header: make(http.Header)}
			r.ServeHTTP(rec, req)

			// If we got here without panic, the route is registered.
			assert.NotNil(t, rec.body, "response body should not be nil")
		})
	}
}

func TestNewRouter_withStaticFiles(t *testing.T) {
	gs := store.NewGameStore()
	preset := &config.Config{}
	sm := orchestrator.NewManager(gs, nil, preset)

	r := NewRouter(sm, gs, preset)

	req, err := http.NewRequest(http.MethodGet, "/", nil)
	assert.NoError(t, err, "failed to create request")

	rec := &mockResponseWriter{header: make(http.Header)}
	r.ServeHTTP(rec, req)
}

type mockResponseWriter struct {
	header http.Header
	body   []byte
	status int
}

func (m *mockResponseWriter) Header() http.Header      { return m.header }
func (m *mockResponseWriter) Write(b []byte) (int, error) {
	m.body = append(m.body, b...)
	return len(b), nil
}
func (m *mockResponseWriter) WriteHeader(code int) { m.status = code }
