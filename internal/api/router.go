package api

import (
	"net/http"
	"sync"

	"dandai/internal/config"
	"dandai/internal/orchestrator"
	"dandai/internal/sse"
	"dandai/internal/store"

	"github.com/go-chi/chi/v5"
)

// Router sets up HTTP routes for D&AI.
type Router struct {
	sessionMgr *orchestrator.Manager
	gameStore  *store.GameStore
	preset     *config.Config
	hubs       map[string]*sse.Hub
	mu         sync.RWMutex
}

// NewRouter creates and configures the chi router.
func NewRouter(sm *orchestrator.Manager, gs *store.GameStore, p *config.Config) http.Handler {
	r := chi.NewRouter()

	router := &Router{
		sessionMgr: sm,
		gameStore:  gs,
		preset:     p,
		hubs:       make(map[string]*sse.Hub),
	}

	setupMiddlewares(r)
	setupRoutes(r, router)

	return r
}
