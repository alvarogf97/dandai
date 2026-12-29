package config

import (
	"encoding/json"
	"os"
)

// SheetLimits defines maximum values for a player character sheet.
type SheetLimits struct {
	MaxAttributes     int `json:"max_attributes"`
	MaxSkills         int `json:"max_skills"`
	MaxHP             int `json:"max_hp"`
	MaxInventorySlots int `json:"max_inventory_slots"`
}

// Config represents a session preset loaded from disk.
type Config struct {
	SheetLimits SheetLimits `json:"sheet_limits"`
	MasterRigor string      `json:"master_rigor"`
}

// Load reads and decodes a preset JSON file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
