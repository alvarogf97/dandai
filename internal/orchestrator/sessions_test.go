package orchestrator

import (
	"dandai/internal/llm"
	"dandai/internal/store"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateSession_stubReturnsNil(t *testing.T) {
	gs := store.NewGameStore()
	llmC := llm.NewClient(llm.Config{})
	m := NewManager(gs, llmC, nil)

	result := m.CreateSession()
	assert.Nil(t, result, "stub should return nil session")
}
