package runtime

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/thesvmm/Lunara/internal/platform"
)

func TestInstalled(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	versions, err := Installed("node")
	if err != nil || len(versions) != 0 {
		t.Fatalf("expected nothing installed, got %v, error %v", versions, err)
	}

	node := filepath.Join(home, ".lunara", "runtimes", "node")
	for _, name := range []string{"22.9.0", "22.10.0", ".install-123"} {
		if err := os.MkdirAll(filepath.Join(node, name), 0755); err != nil {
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

	want := filepath.Join(node, "22.10.0")
	if platform.Detect().OS != "windows" {
		want = filepath.Join(want, "bin")
	}
	if !slices.Equal(directories, []string{want}) {
		t.Errorf("expected [%s], got %v", want, directories)
	}
}
