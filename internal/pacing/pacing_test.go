package pacing

import (
	"dandai/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew_initialState(t *testing.T) {
	p := New()
	assert.NotNil(t, p)
	assert.Equal(t, domain.StatusIdle, p.Current)
}
