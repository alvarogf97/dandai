package engine

import (
	"dandai/internal/config"
	"dandai/internal/store"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewSessionManager(t *testing.T) {
	s := store.NewGameStore()
	preset := &config.Config{}
	sm := NewSessionManager(s, preset)

	assert.NotNil(t, sm)
	assert.Equal(t, s, sm.store)
	assert.Equal(t, preset, sm.preset)
}
