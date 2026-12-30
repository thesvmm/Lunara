package runtime

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestInstalled(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	versions, err := Installed("node")
	if err != nil || len(versions) != 0 {
		t.Fatalf("expected nothing installed, got %v, error %v", versions, err)
	}

	runtimes := filepath.Join(home, ".lunara", "runtimes")
	for _, name := range []string{"node/22.9.0/bin", "node/22.10.0/bin", "node/.install-123", "caddy/2.1.0"} {
		if err := os.MkdirAll(filepath.Join(runtimes, name), 0755); err != nil {
			t.Fatal(err)
		}
	}

	versions, err = Installed("node")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"22.10.0", "22.9.0"}; !slices.Equal(versions, want) {
		t.Errorf("expected %v, got %v", want, versions)
	}

	directories, err := NewRegistry().PathDirectories()
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		filepath.Join(runtimes, "node", "22.10.0", "bin"),
		filepath.Join(runtimes, "caddy", "2.1.0"),
	}
	if !slices.Equal(directories, want) {
		t.Errorf("expected %v, got %v", want, directories)
	}
}
