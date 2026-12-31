package orchestrator

import (
	"dandai/internal/llm"
	"dandai/internal/store"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateSession_stubReturnsValidID(t *testing.T) {
	gs := store.NewGameStore()
	llmC := llm.NewClient(llm.Config{})
	m := NewManager(gs, llmC, nil)

	result := m.CreateSession()
	assert.NotNil(t, result, "stub should return a valid session")
	assert.Equal(t, "stub-session-id", result.ID)
}
