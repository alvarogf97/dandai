package orchestrator

import (
	"dandai/internal/config"
	"dandai/internal/llm"
	"dandai/internal/store"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewManager(t *testing.T) {
	gs := store.NewGameStore()
	llmC := llm.NewClient(llm.Config{})
	preset := &config.Config{}

	m := NewManager(gs, llmC, preset)
	assert.NotNil(t, m)
	assert.Equal(t, gs, m.gameStore)
	assert.Equal(t, llmC, m.llmClient)
	assert.Equal(t, preset, m.preset)
	assert.NotNil(t, m.engineMgr)
}
