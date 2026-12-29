package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSessionStatusConstants(t *testing.T) {
	tests := []struct {
		status SessionStatus
		want   string
	}{
		{StatusIdle, "idle"},
		{StatusGenerating, "generating"},
		{StatusPlaying, "playing"},
		{StatusFinished, "finished"},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, string(tc.status), "SessionStatus %q should equal %q", tc.status, tc.want)
	}
}

func TestPlayer_zeroValue(t *testing.T) {
	p := Player{}
	assert.Empty(t, p.ID, "ID should be empty")
	assert.Empty(t, p.Name, "Name should be empty")
	assert.False(t, p.IsMaster, "IsMaster should be false for zero value")
}

func TestGameSession_zeroValue(t *testing.T) {
	s := GameSession{}
	assert.Empty(t, s.ID, "ID should be empty")
	assert.Empty(t, s.Status, "Status should be zero-value")
	assert.Empty(t, s.Title, "Title should be empty")
	assert.Empty(t, s.PresetPath, "PresetPath should be empty")
}
