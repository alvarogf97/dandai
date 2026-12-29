package pacing

import "dandai/internal/domain"

// Pace controls the narrative speed of the game master.
type Pace struct {
	Current domain.SessionStatus
}

// New creates a pace controller starting at idle.
func New() *Pace {
	return &Pace{Current: domain.StatusIdle}
}
