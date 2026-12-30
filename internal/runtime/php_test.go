package runtime

import (
	"strings"
	"testing"

	"github.com/thesvmm/Lunara/internal/platform"
)

func TestResolvePHPForIntelMac(t *testing.T) {
	checksum := strings.Repeat("a", 64)
	files := `{"cli": {"file": "cli.tar.gz", "sha256": "` + checksum + `"}, "fpm": {"file": "fpm.tar.gz", "sha256": "` + checksum + `"}}`

	tests := map[string]struct{ platform, version, url string }{
		"published again": {"macos-x86_64", "8.4.99", "/cli.tar.gz"},
		"not published":   {"macos-aarch64", "8.4.27", "/php-8.4.27-1-cli-macos-x86_64.tar.gz"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			replace(t, &phpBaseURL, serve(t, map[string][]byte{
				"/versions.json":   []byte(`{"version-files": {"8.4": "version_84.json"}}`),
				"/version_84.json": []byte(`{"php-version": "8.4.99", "artifacts": {"` + test.platform + `": ` + files + `}}`),
			}))

			artifact, err := resolvePHP(New("php", "8.4", ""), platform.Info{OS: "darwin", Architecture: "amd64"})
			if err != nil {
				t.Fatal(err)
			}

			if artifact.Runtime.Version != test.version {
				t.Errorf("expected version %s, got %s", test.version, artifact.Runtime.Version)
			}
			if want := phpBaseURL + test.url; artifact.Archives[0].URL != want {
				t.Errorf("expected %s, got %s", want, artifact.Archives[0].URL)
			}
		})
	}
}

func TestResolvePHPReportsMissingPlatform(t *testing.T) {
	replace(t, &phpBaseURL, serve(t, map[string][]byte{
		"/versions.json":   []byte(`{"version-files": {"8.4": "version_84.json"}}`),
		"/version_84.json": []byte(`{"php-version": "8.4.99", "artifacts": {}}`),
	}))

	_, err := resolvePHP(New("php", "8.4", ""), platform.Info{OS: "windows", Architecture: "amd64"})
	if err == nil || !strings.Contains(err.Error(), "not available for windows/amd64") {
		t.Errorf("unexpected error: %v", err)
	}
}
