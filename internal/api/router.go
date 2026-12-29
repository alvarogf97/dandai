package api

import (
	"encoding/json"
	"net/http"

	"dandai/internal/config"
	"dandai/internal/orchestrator"
	"dandai/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Router sets up HTTP routes for D&AI.
type Router struct {
	sessionMgr *orchestrator.Manager
	gameStore  *store.GameStore
	preset     *config.Config
}

// NewRouter creates and configures the chi router.
func NewRouter(sm *orchestrator.Manager, gs *store.GameStore, p *config.Config) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	router := &Router{sessionMgr: sm, gameStore: gs, preset: p}

	// REST routes
	r.Get("/api/sessions", router.listSessions)
	r.Post("/api/sessions", router.createSession)

	// Serve static web assets
	r.Handle("/*", http.FileServer(http.Dir("web")))

	return r
}

func (r *Router) listSessions(w http.ResponseWriter, _ *http.Request) {
	ids := r.gameStore.ListSessions()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ids)
}

func (r *Router) createSession(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Title       string `json:"title"`
		PresetPath  string `json:"preset_path"`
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
