package runtime

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thesvmm/Lunara/internal/platform"
)

func TestResolveMySQL(t *testing.T) {
	for system := range mysqlReleases {
		artifact, err := resolveMySQL(New("mysql", "8.4", ""), system)
		if err != nil {
			t.Errorf("%v: %v", system, err)
			continue
		}

		// The version is the folder name, so it must match the download.
		if !strings.Contains(artifact.Archives[0].URL, "/mysql-"+artifact.Runtime.Version+"-") {
			t.Errorf("%v: version %s does not match %s", system, artifact.Runtime.Version, artifact.Archives[0].URL)
		}
	}

	_, err := resolveMySQL(New("mysql", "8.4", ""), platform.Info{OS: "linux", Architecture: "arm64"})
	if err == nil || !strings.Contains(err.Error(), "not available for linux/arm64") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExtractTarXz(t *testing.T) {
	if _, err := exec.LookPath("xz"); err != nil {
		t.Skip("xz is not installed")
	}

	compress := func(content []byte) string {
		t.Helper()

		path := filepath.Join(t.TempDir(), "archive.tar.gz")
		if err := os.WriteFile(path, content, 0644); err != nil {
			t.Fatal(err)
		}

		// Turn the gzip archive of the other tests into an xz archive.
		script := `gzip -dc "$1" | xz > "$1.xz"`
		if output, err := exec.Command("sh", "-c", script, "sh", path).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, output)
		}

		return path + ".xz"
	}

	archive := compress(tarGz(t, "mysql/bin/mysqld", "program"))

	destination := t.TempDir()
	if err := extractTarXz(archive, destination, true); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(filepath.Join(destination, "bin", "mysqld")); err != nil || string(content) != "program" {
		t.Errorf("unexpected content %q, error %v", content, err)
	}

	if err := extractTarXz(compress(tarGz(t, "mysql/../../outside", "bad")), t.TempDir(), true); err == nil {
		t.Error("expected an error for a file outside of the destination")
	}

	// A damaged archive must not count as a complete one.
	data, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(archive, data[:len(data)-10], 0644); err != nil {
		t.Fatal(err)
	}
	if err := extractTarXz(archive, t.TempDir(), true); err == nil {
		t.Error("expected an error for a damaged archive")
	}
}
