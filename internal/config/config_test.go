package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadExample(t *testing.T) {
	path := filepath.Join("..", "..", "config.json.example")
	if _, err := os.Stat(path); err != nil {
		t.Skip("config.json.example not present")
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Accounts) < 1 {
		t.Fatal("expected accounts")
	}
	if cfg.LeaderIndex() != 0 {
		t.Fatalf("expected leader at 0, got %d", cfg.LeaderIndex())
	}
}

func TestValidateMissingWowExe(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "empty.json"))
	if err == nil {
		t.Fatal("expected error")
	}
}
