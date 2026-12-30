package cli

import (
	"testing"

	"github.com/adtzslowy/Lunara/internal/config"
)

func TestInitCreatesDefaultConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	if err := initLunara(); err != nil {
		t.Fatalf("init: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg != config.Default() {
		t.Errorf("expected %+v, got %+v", config.Default(), cfg)
	}
}

func TestInitKeepsExistingConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	custom := config.Default()
	custom.Proxy.Provider = "nginx"

	if err := initLunara(); err != nil {
		t.Fatalf("first init: %v", err)
	}

	if err := config.Save(custom); err != nil {
		t.Fatalf("save config: %v", err)
	}

	if err := initLunara(); err != nil {
		t.Fatalf("second init: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg != custom {
		t.Errorf("config was overwritten: expected %+v, got %+v", custom, cfg)
	}
}
