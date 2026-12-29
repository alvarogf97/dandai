package orchestrator

import "dandai/internal/domain"

// CreateSession initializes a new game session and returns it.
func (m *Manager) CreateSession() *domain.GameSession {
	return nil // stub: delegated to store in production
}
