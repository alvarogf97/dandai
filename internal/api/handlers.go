package api

import (
	"encoding/json"
	"net/http"

	"dandai/internal/sse"

	"github.com/go-chi/chi/v5"
)

// setupRoutes registers all API routes on the chi router.
func setupRoutes(r *chi.Mux, router *Router) {
	// API routes under /api/...
	r.Get("/api/sessions", router.listSessions)
	r.Post("/api/sessions", router.createSession)

	// SSE endpoint per session under /api/sessions/{id}/sse
	r.Get("/api/sessions/{id}/sse", router.handleSSE)

	// Static files at root — must be registered last to avoid
	// conflicting with the /api/* routes above.
	r.Handle("/*", http.FileServer(http.Dir("web")))
}

// listSessions handles GET /api/sessions.
func (r *Router) listSessions(w http.ResponseWriter, _ *http.Request) {
	ids := r.gameStore.ListSessions()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ids)
}

// createSession handles POST /api/sessions.
func (r *Router) createSession(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Title      string `json:"title"`
		PresetPath string `json:"preset_path"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	session := r.sessionMgr.CreateSession()
	r.gameStore.CreateSession(session.ID, body.Title, body.PresetPath)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(session)
}

// handleSSE returns the SSE Hub for a given session ID, creating one if needed.
func (r *Router) handleSSE(w http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")

	r.mu.Lock()
	hub, exists := r.hubs[id]
	if !exists {
		hub = sse.NewHub()
		r.hubs[id] = hub
	}
	r.mu.Unlock()

	hub.HandleSSE(w, req)
}
