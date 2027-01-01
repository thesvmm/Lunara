package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thesvmm/Lunara/internal/project"
)

func TestWriteCaddyfiles(t *testing.T) {
	tests := map[string]struct {
		existing, want, message string
	}{
		"no Caddyfile":            {"", defaultCaddyfile, ""},
		"old default is upgraded": {oldCaddyfile, defaultCaddyfile, ""},
		"custom is kept":          {"# custom\n" + importProjects, "# custom\n" + importProjects, ""},
		"custom without import":   {"# custom", "# custom", "add this line"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)

			website := filepath.Join(home, "my shop")
			for _, p := range []project.Project{{Name: "blog", Port: 3000}, {Name: "shop", Folder: website}} {
				if err := project.Save(p); err != nil {
					t.Fatal(err)
				}
			}

			directory := t.TempDir()
			path := filepath.Join(directory, "Caddyfile")
			if test.existing != "" {
				if err := os.WriteFile(path, []byte(test.existing), 0644); err != nil {
					t.Fatal(err)
				}
			}

			_, err := writeCaddyfiles(directory)
			if test.message == "" && err != nil {
				t.Fatal(err)
			}
			if test.message != "" && (err == nil || !strings.Contains(err.Error(), test.message)) {
				t.Errorf("expected error containing %q, got %v", test.message, err)
			}

			if data, err := os.ReadFile(path); err != nil || string(data) != test.want {
				t.Errorf("unexpected Caddyfile %q, error %v", data, err)
			}

			sites, err := os.ReadFile(filepath.Join(directory, "projects.caddy"))
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{
				"http://blog.localhost {", "reverse_proxy localhost:3000",
				"http://shop.localhost {", `root * "` + filepath.ToSlash(website) + `"`,
				`php_fastcgi "unix/` + filepath.ToSlash(home) + `/.lunara/services/php/php.sock"`,
			} {
				if !strings.Contains(string(sites), want) {
					t.Errorf("projects.caddy does not contain %q:\n%s", want, sites)
				}
			}
		})
	}
}
