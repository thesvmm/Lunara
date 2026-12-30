package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitFailsOnBrokenConfig(t *testing.T) {
	commands := map[string]func() error{
		"init":        initLunara,
		"config init": initializeConfig,
	}

	for name, run := range commands {
		t.Run(name, func(t *testing.T) {
			home := setupHome(t)

			path := filepath.Join(home, ".lunara", "config.json")
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("{broken"), 0644); err != nil {
				t.Fatal(err)
			}

			if err := run(); err == nil {
				t.Error("expected an error for a broken config, got nil")
			}

			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "{broken" {
				t.Errorf("broken config was overwritten: %q", data)
			}
		})
	}
}
