package store

import (
	"dandai/internal/domain"
	"sync"
)

// GameStore provides in-memory persistence for sessions and players.
type GameStore struct {
	mu       sync.RWMutex
	sessions map[string]*domain.GameSession
}

// NewGameStore creates a new game store.
func NewGameStore() *GameStore {
	return &GameStore{sessions: make(map[string]*domain.GameSession)}
}

// CreateSession stores a new session and returns it.
func (s *GameStore) CreateSession(id, title, presetPath string) *domain.GameSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	sec := &domain.GameSession{
		ID:         id,
		Title:      title,
		PresetPath: presetPath,
	}
	s.sessions[id] = sec
	return sec
}

// GetSession returns the session with the given ID.
func (s *GameStore) GetSession(id string) (*domain.GameSession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sec, ok := s.sessions[id]
	return sec, ok
}

// ListSessions returns all sessions.
func (s *GameStore) ListSessions() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var ids []string
	for id := range s.sessions {
		ids = append(ids, id)
	}
	return ids
}

// UpdateSessionStatus updates the status of a session.
func (s *GameStore) UpdateSessionStatus(id string, status domain.SessionStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sec, ok := s.sessions[id]; ok {
		sec.Status = status
	}
}
