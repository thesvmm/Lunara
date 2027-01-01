package runtime

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/sha512"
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

// archiveFor returns an archive with one file, in the format of this system.
func archiveFor(t *testing.T, entry string) (archive []byte, extension string) {
	t.Helper()

	if platform.Detect().OS == "windows" {
		return zipped(t, entry, "hello"), ".zip"
	}

	return tarGz(t, entry, "hello"), ".tar.gz"
}

// serve starts a fake download server and an empty home folder.
func serve(t *testing.T, files map[string][]byte) string {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content, found := files[r.URL.Path]
		if !found {
			http.NotFound(w, r)
			return
		}
		w.Write(content)
	}))
	t.Cleanup(server.Close)

	return server.URL
}

func replace(t *testing.T, variable *string, value string) {
	t.Helper()

	original := *variable
	*variable = value
	t.Cleanup(func() { *variable = original })
}

// serveNode fakes nodejs.org. An empty checksum means the correct one.
func serveNode(t *testing.T, entry, checksum string) {
	t.Helper()

	system := platform.Detect()
	archive, extension := archiveFor(t, entry)
	osName := strings.Replace(system.OS, "windows", "win", 1)
	architecture := strings.Replace(system.Architecture, "amd64", "x64", 1)
	file := "node-v22.1.0-" + osName + "-" + architecture + extension

	if checksum == "" {
		checksum = fmt.Sprintf("%x", sha256.Sum256(archive))
	}

	replace(t, &nodeBaseURL, serve(t, map[string][]byte{
		"/latest-v22.x/SHASUMS256.txt": []byte(checksum + "  " + file + "\n"),
		"/v22.1.0/" + file:             archive,
	}))
}

// serveCaddy fakes the Go module proxy and the Caddy releases on GitHub.
func serveCaddy(t *testing.T) {
	t.Helper()

	system := platform.Detect()
	archive, extension := archiveFor(t, "caddy")
	osName := strings.Replace(system.OS, "darwin", "mac", 1)
	file := "caddy_2.1.0_" + osName + "_" + system.Architecture + extension

	url := serve(t, map[string][]byte{
		"/v2/@latest":                       []byte(`{"Version":"v2.1.0"}`),
		"/v2.1.0/caddy_2.1.0_checksums.txt": fmt.Appendf(nil, "%x  %s\n", sha512.Sum512(archive), file),
		"/v2.1.0/" + file:                   archive,
	})

	replace(t, &caddyVersionURL, url)
	replace(t, &caddyBaseURL, url)
}

// servePHP fakes dl.static-php.dev, which has one archive for each program.
func servePHP(t *testing.T) {
	t.Helper()

	system := platform.Detect()
	osName := strings.Replace(system.OS, "darwin", "macos", 1)
	architecture := strings.NewReplacer("amd64", "x86_64", "arm64", "aarch64").Replace(system.Architecture)

	cli, fpm := tarGz(t, "php", "hello"), tarGz(t, "php-fpm", "hello")

	replace(t, &phpBaseURL, serve(t, map[string][]byte{
		"/versions.json": []byte(`{"version-files": {"8.4": "version_84.json"}}`),
		"/version_84.json": fmt.Appendf(nil, `{
			"php-version": "8.4.1",
			"artifacts": {"%s-%s": {
				"revision": 1,
				"cli": {"file": "cli.tar.gz", "sha256": "%x"},
				"fpm": {"file": "fpm.tar.gz", "sha256": "%x"}
			}}
		}`, osName, architecture, sha256.Sum256(cli), sha256.Sum256(fpm)),
		"/cli.tar.gz": cli,
		"/fpm.tar.gz": fpm,
	}))
}

func TestInstall(t *testing.T) {
	tests := []struct {
		name, major, version string
		programs             []string
		serve                func(t *testing.T)
	}{
		{"node", "22", "22.1.0", []string{"bin/node"}, func(t *testing.T) { serveNode(t, "node-v22.1.0/bin/node", "") }},
		{"caddy", "2", "2.1.0", []string{"caddy"}, serveCaddy},
		{"php", "8.4", "8.4.1", []string{"php", "php-fpm"}, servePHP},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.name == "php" && platform.Detect().OS == "windows" {
				t.Skip("PHP is not supported on Windows yet")
			}

			test.serve(t)

			// The second run must accept the existing installation.
			for range 2 {
				path, err := Install(New(test.name, test.major, ""))
				if err != nil {
					t.Fatalf("install: %v", err)
				}

				if filepath.Base(path) != test.version {
					t.Errorf("expected the exact version in the path, got %s", path)
				}

				for _, program := range test.programs {
					data, err := os.ReadFile(filepath.Join(path, program))
					if err != nil || string(data) != "hello" {
						t.Errorf("%s: unexpected content %q, error %v", program, data, err)
					}
				}
			}
		})
	}
}

func TestInstallRejectsBadArchive(t *testing.T) {
	tests := map[string]struct{ entry, checksum, message string }{
		"wrong checksum":   {"node/bin/node", strings.Repeat("0", 64), "checksum mismatch"},
		"invalid checksum": {"node/bin/node", "abc", "invalid checksum"},
		"path traversal":   {"node/../../escaped", "", "escapes"},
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
	if _, err := Install(New("postgresql", "17", "")); err == nil {
		t.Error("expected an error, got nil")
	}
}
