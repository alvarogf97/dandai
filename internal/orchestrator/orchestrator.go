package orchestrator

import (
	"dandai/internal/config"
	"dandai/internal/engine"
	"dandai/internal/llm"
	"dandai/internal/store"
)

// Manager coordinates the game session lifecycle.
type Manager struct {
	gameStore *store.GameStore
	llmClient *llm.Client
	preset    *config.Config
	engineMgr *engine.SessionManager
}

// NewManager creates a new orchestrator.
func NewManager(gs *store.GameStore, llmC *llm.Client, p *config.Config) *Manager {
	eng := engine.NewSessionManager(gs, p)
	return &Manager{
		gameStore: gs,
		llmClient: llmC,
		preset:    p,
		engineMgr: eng,
	}
}
