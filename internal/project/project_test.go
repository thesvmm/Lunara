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
	folder := filepath.Join(setupHome(t), "my blog")

	// Saving "blog" again must replace the port with the folder.
	for _, p := range []Project{{"shop", 4000, ""}, {"blog", 3000, ""}, {"blog", 0, folder}} {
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

	expect(Project{"blog", 0, folder}, Project{"shop", 4000, ""})

	if err := Remove("blog"); err != nil {
		t.Fatal(err)
	}
	expect(Project{"shop", 4000, ""})

	if err := Remove("blog"); err == nil {
		t.Error("expected an error for an unknown project, got nil")
	}
}

func TestSaveRejectsInvalidProjects(t *testing.T) {
	home := setupHome(t)

	for _, p := range []Project{
		{"", 3000, ""}, {"Blog", 3000, ""}, {"my blog", 3000, ""}, {"-blog", 3000, ""},
		{"blog-", 3000, ""}, {"../blog", 3000, ""}, {"a.b", 3000, ""}, {"blog\n", 3000, ""},
		{strings.Repeat("a", 64), 3000, ""},
		{"blog", 0, ""}, {"blog", 80, ""}, {"blog", 65536, ""},
		{"blog", 3000, home}, {"blog", 0, "relative"},
		{"blog", 0, home + "/{env.HOME}"}, {"blog", 0, home + `/a"b`}, {"blog", 0, home + "/a\nb"},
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

	if err := Save(Project{"blog", 3000, ""}); err != nil {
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

func TestRoot(t *testing.T) {
	folder := t.TempDir()
	p := Project{Name: "blog", Folder: folder}

	// A public folder without index.php is not the root of a framework.
	public := filepath.Join(folder, "public")
	if err := os.Mkdir(public, 0755); err != nil {
		t.Fatal(err)
	}
	if got := p.Root(); got != folder {
		t.Errorf("expected %s, got %s", folder, got)
	}

	if err := os.WriteFile(filepath.Join(public, "index.php"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if got := p.Root(); got != public {
		t.Errorf("expected %s, got %s", public, got)
	}
}
