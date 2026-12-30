package cli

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

func TestDoctorFailsBeforeInit(t *testing.T) {
	setupHome(t)

	if err := doctor(); err == nil {
		t.Error("expected an error before init, got nil")
	}
}

func TestDoctorPassesAfterInit(t *testing.T) {
	setupHome(t)

	if err := initLunara(); err != nil {
		t.Fatalf("init: %v", err)
	}

	if err := doctor(); err != nil {
		t.Errorf("expected no error after init, got: %v", err)
	}
}

func TestDoctorFailsOnBrokenConfig(t *testing.T) {
	home := setupHome(t)

	if err := initLunara(); err != nil {
		t.Fatalf("init: %v", err)
	}

	path := filepath.Join(home, ".lunara", "config.json")
	if err := os.WriteFile(path, []byte("{broken"), 0644); err != nil {
		t.Fatalf("write broken config: %v", err)
	}

	if err := doctor(); err == nil {
		t.Error("expected an error for a broken config, got nil")
	}
}

func TestDoctorFailsOnMissingDirectory(t *testing.T) {
	home := setupHome(t)

	if err := initLunara(); err != nil {
		t.Fatalf("init: %v", err)
	}

	if err := os.Remove(filepath.Join(home, ".lunara", "logs")); err != nil {
		t.Fatalf("remove logs directory: %v", err)
	}

	if err := doctor(); err == nil {
		t.Error("expected an error for a missing directory, got nil")
	}
}
