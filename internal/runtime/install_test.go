package runtime

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thesvmm/Lunara/internal/platform"
)

func tarGz(t *testing.T, name, content string) []byte {
	t.Helper()

	var buffer bytes.Buffer
	compressed := gzip.NewWriter(&buffer)
	writer := tar.NewWriter(compressed)

	if err := writer.WriteHeader(&tar.Header{Name: name, Mode: 0755, Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	compressed.Close()

	return buffer.Bytes()
}

func zipped(t *testing.T, name, content string) []byte {
	t.Helper()

	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)

	entry, err := writer.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	writer.Close()

	return buffer.Bytes()
}

// serveNode starts a fake nodejs.org. An empty checksum means the correct one.
func serveNode(t *testing.T, entry, checksum string) {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	system := platform.Detect()
	osName, extension, archive := system.OS, ".tar.gz", tarGz(t, entry, "hello")
	if system.OS == "windows" {
		osName, extension, archive = "win", ".zip", zipped(t, entry, "hello")
	}

	file := "node-v22.1.0-" + osName + "-" + strings.Replace(system.Architecture, "amd64", "x64", 1) + extension
	if checksum == "" {
		checksum = fmt.Sprintf("%x", sha256.Sum256(archive))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/latest-v22.x/SHASUMS256.txt", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", checksum, file)
	})
	mux.HandleFunc("/v22.1.0/"+file, func(w http.ResponseWriter, _ *http.Request) {
		w.Write(archive)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	original := nodeBaseURL
	nodeBaseURL = server.URL
	t.Cleanup(func() { nodeBaseURL = original })
}

func TestInstallNode(t *testing.T) {
	serveNode(t, "node-v22.1.0/bin/node", "")

	// The second run must accept the existing installation.
	for range 2 {
		path, err := Install(New("node", "22", ""))
		if err != nil {
			t.Fatalf("install: %v", err)
		}

		if filepath.Base(path) != "22.1.0" {
			t.Errorf("expected the exact version in the path, got %s", path)
		}

		data, err := os.ReadFile(filepath.Join(path, "bin", "node"))
		if err != nil || string(data) != "hello" {
			t.Errorf("unexpected content %q, error %v", data, err)
		}
	}
}

func TestInstallRejectsBadArchive(t *testing.T) {
	tests := map[string]struct{ entry, checksum, message string }{
		"wrong checksum": {"node/bin/node", strings.Repeat("0", 64), "checksum mismatch"},
		"path traversal": {"node/../../escaped", "", "escapes"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			serveNode(t, test.entry, test.checksum)

			_, err := Install(New("node", "22", ""))
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("expected error containing %q, got %v", test.message, err)
			}

			home, err := platform.LunaraHome()
			if err != nil {
				t.Fatal(err)
			}

			for _, pattern := range []string{"runtimes/node/*", "runtimes/node/.*", "cache/*", "runtimes/escaped"} {
				if left, _ := filepath.Glob(filepath.Join(home, pattern)); len(left) > 0 {
					t.Errorf("files left behind: %v", left)
				}
			}
		})
	}
}

func TestInstallRejectsUnsupportedRuntime(t *testing.T) {
	if _, err := Install(New("php", "8.4", "")); err == nil {
		t.Error("expected an error, got nil")
	}
}
