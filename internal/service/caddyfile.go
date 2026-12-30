package service

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/thesvmm/Lunara/internal/project"
)

const (
	importProjects = "import projects.caddy"

	defaultCaddyfile = `{
	admin off
	persist_config off
}

` + importProjects + `

http://localhost {
	import local_only
	respond "Lunara is working!"
}
`

	// Lunara created this file before it had projects.
	oldCaddyfile = `{
	admin off
	persist_config off
}

http://localhost {
	respond "Lunara is working!"
}
`

	// Caddy listens on every address, because macOS only allows port 80
	// without sudo that way. This refuses requests from other computers.
	projectsHeader = `# Lunara replaces this file. Use "lunara project" to change it.

(local_only) {
	@outside not remote_ip 127.0.0.1 ::1
	abort @outside
}
`

	projectTemplate = `
http://%[1]s {
	import local_only
	reverse_proxy localhost:%[2]d

	handle_errors 502 {
		respond "%[3]s is not running on port %[2]d" 502
	}
}
`
)

// writeCaddyfiles writes the projects and returns the path of the Caddyfile,
// which belongs to the user and is only created if there is none.
func writeCaddyfiles(directory string) (string, error) {
	projects, err := project.List()
	if err != nil {
		return "", err
	}

	var sites strings.Builder
	sites.WriteString(projectsHeader)
	for _, p := range projects {
		fmt.Fprintf(&sites, projectTemplate, p.Host(), p.Port, p.Name)
	}

	if err := os.WriteFile(filepath.Join(directory, "projects.caddy"), []byte(sites.String()), 0644); err != nil {
		return "", fmt.Errorf("write projects: %w", err)
	}

	caddyfile := filepath.Join(directory, "Caddyfile")

	data, err := os.ReadFile(caddyfile)
	if errors.Is(err, fs.ErrNotExist) || string(data) == oldCaddyfile {
		if err := os.WriteFile(caddyfile, []byte(defaultCaddyfile), 0644); err != nil {
			return "", fmt.Errorf("create Caddyfile: %w", err)
		}

		return caddyfile, nil
	}
	if err != nil {
		return "", fmt.Errorf("read Caddyfile: %w", err)
	}

	if len(projects) > 0 && !strings.Contains(string(data), importProjects) {
		return "", fmt.Errorf("add this line to %s to use projects: %s", caddyfile, importProjects)
	}

	return caddyfile, nil
}
