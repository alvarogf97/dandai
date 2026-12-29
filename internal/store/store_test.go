package store

import (
	"dandai/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewGameStore(t *testing.T) {
	s := NewGameStore()
	assert.NotNil(t, s)
	assert.NotNil(t, s.sessions)
	assert.Empty(t, s.sessions)
}

func TestCreateSession(t *testing.T) {
	s := NewGameStore()
	sec := s.CreateSession("sess-1", "Test Game", "config/presets/relaxed.json")

	assert.Equal(t, "sess-1", sec.ID)
	assert.Equal(t, "Test Game", sec.Title)
	assert.Equal(t, "config/presets/relaxed.json", sec.PresetPath)
	assert.Empty(t, sec.Status)
}

func TestCreateSession_persists(t *testing.T) {
	s := NewGameStore()
	s.CreateSession("sess-2", "Persist Game", "")

	got, ok := s.GetSession("sess-2")
	assert.True(t, ok)
	assert.Equal(t, "Persist Game", got.Title)
}

func TestCreateSession_overwrite(t *testing.T) {
	s := NewGameStore()
	s.CreateSession("sess-3", "First", "")
	s.CreateSession("sess-3", "Second", "")

	got, ok := s.GetSession("sess-3")
	assert.True(t, ok)
	assert.Equal(t, "Second", got.Title)
}

func TestGetSession_notFound(t *testing.T) {
	s := NewGameStore()
	_, ok := s.GetSession("nope")
	assert.False(t, ok)
}

func TestListSessions_empty(t *testing.T) {
	s := NewGameStore()
	ids := s.ListSessions()
	assert.Empty(t, ids)
}

func TestListSessions_containsAll(t *testing.T) {
	s := NewGameStore()
	s.CreateSession("a", "", "")
	s.CreateSession("b", "", "")
	s.CreateSession("c", "", "")

	ids := s.ListSessions()
	assert.Len(t, ids, 3)

	seen := make(map[string]bool)
	for _, id := range ids {
		seen[id] = true
	}
	for _, want := range []string{"a", "b", "c"} {
		assert.True(t, seen[want], "ID %q should be in list", want)
	}
}

func TestUpdateSessionStatus(t *testing.T) {
	s := NewGameStore()
	s.CreateSession("sess-4", "", "")

	s.UpdateSessionStatus("sess-4", domain.StatusGenerating)
	got, _ := s.GetSession("sess-4")
	assert.Equal(t, domain.StatusGenerating, got.Status)

	s.UpdateSessionStatus("sess-4", domain.StatusPlaying)
	got, _ = s.GetSession("sess-4")
	assert.Equal(t, domain.StatusPlaying, got.Status)
}

func TestUpdateSessionStatus_nonExistent(t *testing.T) {
	s := NewGameStore()
	// Should not panic or error for non-existent session.
	assert.NotPanics(t, func() {
		s.UpdateSessionStatus("ghost", domain.StatusFinished)
	})
}
