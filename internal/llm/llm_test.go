package llm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewClient_defaultConfig(t *testing.T) {
	c := NewClient(Config{})
	assert.NotNil(t, c)
	assert.Empty(t, c.baseURL, "baseURL should be empty for default config")
	assert.Equal(t, 0, c.timeout, "timeout should be 0 for default config")
}

func TestNewClient_customConfig(t *testing.T) {
	c := NewClient(Config{BaseURL: "http://localhost:1234", Timeout: 30})
	assert.NotNil(t, c)
	assert.Equal(t, "http://localhost:1234", c.baseURL)
	assert.Equal(t, 30, c.timeout)
}

func TestGenerateNarrative_returnsNilForNow(t *testing.T) {
	c := NewClient(Config{})
	ctx := context.Background()
	narrative, err := c.GenerateNarrative(ctx, "test prompt")
	assert.NoError(t, err)
	assert.Empty(t, narrative, "narrative should be empty (stub)")
}
