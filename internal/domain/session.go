package domain

import "time"

// Player represents a connected player in a session.
type Player struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsMaster bool   `json:"is_master"`
}

// GameSession represents an active RPG session.
type GameSession struct {
	ID            string    `json:"id"`
	CreatedAt     time.Time `json:"created_at"`
	Status        SessionStatus
	Title         string          `json:"title"`
	PresetPath    string          `json:"preset_path"`
	Players       []Player        `json:"players,omitempty"`
	CharacterSheets map[string]interface{} `json:"character_sheets,omitempty"`
}

// SessionStatus tracks the current phase of a game.
type SessionStatus string

const (
	StatusIdle       SessionStatus = "idle"
	StatusGenerating SessionStatus = "generating"
	StatusPlaying    SessionStatus = "playing"
	StatusFinished   SessionStatus = "finished"
)
