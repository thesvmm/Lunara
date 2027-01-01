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

	portTemplate = `
http://%[1]s {
	import local_only
	reverse_proxy localhost:%[2]d

	handle_errors 502 {
		respond "%[3]s is not running on port %[2]d" 502
	}
}
`

	// try_files also finds index.html, so that static websites work too.
	folderTemplate = `
http://%[1]s {
	import local_only
	root * "%[2]s"
	php_fastcgi "unix/%[3]s" {
		try_files {path} {path}/index.php {path}/index.html index.php =404
	}
	file_server

	handle_errors 502 {
		respond "PHP is not running, start it with: lunara start php" 502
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

	socket, err := phpSocket()
	if err != nil {
		return "", err
	}

	var sites strings.Builder
	sites.WriteString(projectsHeader)
	for _, p := range projects {
		if p.Folder != "" {
			fmt.Fprintf(&sites, folderTemplate, p.Host(), filepath.ToSlash(p.Root()), filepath.ToSlash(socket))
		} else {
			fmt.Fprintf(&sites, portTemplate, p.Host(), p.Port, p.Name)
		}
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
