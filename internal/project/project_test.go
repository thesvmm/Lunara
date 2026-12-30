package project

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func setupHome(t *testing.T) string {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	return home
}

func TestSaveListRemove(t *testing.T) {
	setupHome(t)

	// Saving "blog" again must change its port.
	for _, p := range []Project{{"shop", 4000}, {"blog", 3000}, {"blog", 3001}} {
		if err := Save(p); err != nil {
			t.Fatalf("save %v: %v", p, err)
		}
	}

	expect := func(want ...Project) {
		t.Helper()

		if got, err := List(); err != nil || !slices.Equal(got, want) {
			t.Errorf("expected %v, got %v, error %v", want, got, err)
		}
	}

	expect(Project{"blog", 3001}, Project{"shop", 4000})

	if err := Remove("blog"); err != nil {
		t.Fatal(err)
	}
	expect(Project{"shop", 4000})

	if err := Remove("blog"); err == nil {
		t.Error("expected an error for an unknown project, got nil")
	}
}

func TestSaveRejectsInvalidProjects(t *testing.T) {
	home := setupHome(t)

	for _, p := range []Project{
		{"", 3000}, {"Blog", 3000}, {"my blog", 3000}, {"-blog", 3000}, {"blog-", 3000},
		{"../blog", 3000}, {"a.b", 3000}, {"blog\n", 3000}, {strings.Repeat("a", 64), 3000},
		{"blog", 0}, {"blog", 80}, {"blog", 65536},
	} {
		if err := Save(p); err == nil {
			t.Errorf("expected an error for %+v, got nil", p)
		}
	}

	if _, err := os.Stat(filepath.Join(home, ".lunara")); err == nil {
		t.Error("an invalid project created files")
	}
}

func TestRemoveOnlyRemovesProjects(t *testing.T) {
	home := setupHome(t)

	if err := Save(Project{"blog", 3000}); err != nil {
		t.Fatal(err)
	}

	config := filepath.Join(home, ".lunara", "config.json")
	if err := os.WriteFile(config, nil, 0644); err != nil {
		t.Fatal(err)
	}

	if err := Remove("../config"); err == nil {
		t.Error("expected an error, got nil")
	}

	if _, err := os.Stat(config); err != nil {
		t.Errorf("config was removed: %v", err)
	}
}
