package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoad_validFile(t *testing.T) {
	tmpDir := t.TempDir()
	content := `{"sheet_limits":{"max_attributes":10,"max_skills":8,"max_hp":30,"max_inventory_slots":5},"master_rigor":"balanced"}`
	path := filepath.Join(tmpDir, "preset.json")
	assert.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	cfg, err := Load(path)
	assert.NoError(t, err)
	assert.NotNil(t, cfg)
	assert.Equal(t, 10, cfg.SheetLimits.MaxAttributes)
	assert.Equal(t, 8, cfg.SheetLimits.MaxSkills)
	assert.Equal(t, 30, cfg.SheetLimits.MaxHP)
	assert.Equal(t, 5, cfg.SheetLimits.MaxInventorySlots)
	assert.Equal(t, "balanced", cfg.MasterRigor)
}

func TestLoad_nonExistentFile(t *testing.T) {
	_, err := Load("/nonexistent/preset.json")
	assert.Error(t, err)
}

func TestLoad_invalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "bad.json")
	os.WriteFile(path, []byte("{not valid json"), 0o644)

	_, err := Load(path)
	assert.Error(t, err)
}
