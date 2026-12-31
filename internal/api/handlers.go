package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// setupRoutes registers all API routes on the chi router.
func setupRoutes(r *chi.Mux, router *Router) {
	r.Get("/api/sessions", router.listSessions)
	r.Post("/api/sessions", router.createSession)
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
