package orchestrator

import "dandai/internal/domain"

// CreateSession initializes a new game session and returns it.
func (m *Manager) CreateSession() *domain.GameSession {
	return &domain.GameSession{ID: "stub-session-id"}
}
