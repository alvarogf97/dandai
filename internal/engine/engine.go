package engine

import (
	"dandai/internal/config"
	"dandai/internal/store"
)

// SessionManager handles core game mechanics: rolls, damage, skill checks.
type SessionManager struct {
	store  *store.GameStore
	preset *config.Config
}

// NewSessionManager creates a new engine manager.
func NewSessionManager(s *store.GameStore, p *config.Config) *SessionManager {
	return &SessionManager{store: s, preset: p}
}
