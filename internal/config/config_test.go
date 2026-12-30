package config

import (
	"os"
	"path/filepath"
	"testing"
)

func setupHome(t *testing.T) string {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	return home
}

func TestSaveCreatesMissingDirectory(t *testing.T) {
	setupHome(t)

	if err := Save(Default()); err != nil {
		t.Fatalf("save config: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg != Default() {
		t.Errorf("expected %+v, got %+v", Default(), cfg)
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	tests := map[string]string{
		"broken JSON":         `{broken`,
		"empty object":        `{}`,
		"unsupported version": `{"version": 99, "proxy": {"provider": "caddy"}}`,
		"missing provider":    `{"version": 2}`,
		"unknown provider":    `{"version": 2, "proxy": {"provider": "banana"}}`,
	}

	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			home := setupHome(t)

			if err := Save(Default()); err != nil {
				t.Fatalf("save config: %v", err)
			}

			path := filepath.Join(home, ".lunara", "config.json")
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				t.Fatalf("write config: %v", err)
			}

			if cfg, err := Load(); err == nil {
				t.Errorf("expected an error, got config %+v", cfg)
			}
		})
	}
}
