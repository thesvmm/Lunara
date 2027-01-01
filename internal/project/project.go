package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/thesvmm/Lunara/internal/platform"
)

const extension = ".json"

// The name is part of a host name, such as blog.localhost.
var validName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// Project is an application that listens on a local port, or a folder with a
// PHP or static website.
type Project struct {
	Name   string `json:"-"` // the file name
	Port   int    `json:"port,omitempty"`
	Folder string `json:"folder,omitempty"`
}

func (p Project) Host() string {
	return p.Name + ".localhost"
}

// Root returns the folder that the web server must show. Frameworks such as
// Laravel and Symfony keep their other files outside of "public".
func (p Project) Root() string {
	public := filepath.Join(p.Folder, "public")
	if info, err := os.Stat(filepath.Join(public, "index.php")); err == nil && !info.IsDir() {
		return public
	}

	return p.Folder
}

func (p Project) Validate() error {
	if !validName.MatchString(p.Name) {
		return fmt.Errorf("invalid project name %q, use lowercase letters, numbers and dashes", p.Name)
	}

	if p.Folder != "" {
		if p.Port != 0 {
			return errors.New("a project has a port or a folder, not both")
		}

		if !filepath.IsAbs(p.Folder) {
			return fmt.Errorf("folder %q is not an absolute path", p.Folder)
		}

		// These have a special meaning in a Caddyfile.
		if strings.ContainsAny(filepath.ToSlash(p.Folder), "\"\\`{}\r\n") {
			return fmt.Errorf("folder %q has a character that is not supported", p.Folder)
		}

		return nil
	}

	if p.Port < 1 || p.Port > 65535 {
		return fmt.Errorf("invalid port %d, use a number from 1 to 65535", p.Port)
	}

	if p.Port == 80 {
		return errors.New("port 80 is used by Lunara, run the project on another port")
	}

	return nil
}

// Save adds the project, or changes it if the name already exists.
func Save(p Project) error {
	if err := p.Validate(); err != nil {
		return err
	}

	path, err := path(p.Name)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(p, "", "\t")
	if err != nil {
		return fmt.Errorf("encode project: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create project directory: %w", err)
	}

	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		return fmt.Errorf("write project: %w", err)
	}

	return nil
}

func Remove(name string) error {
	// Without this check, a name such as "../config" could remove other files.
	if !validName.MatchString(name) {
		return fmt.Errorf("unknown project: %s", name)
	}

	path, err := path(name)
	if err != nil {
		return err
	}

	err = os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("unknown project: %s", name)
	}
	if err != nil {
		return fmt.Errorf("remove project: %w", err)
	}

	return nil
}

// List returns all projects, sorted by name.
func List() ([]Project, error) {
	directory, err := platform.ProjectDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read projects: %w", err)
	}

	var projects []Project
	for _, entry := range entries {
		name, isProject := strings.CutSuffix(entry.Name(), extension)
		if !isProject {
			continue
		}

		p, err := load(name)
		if err != nil {
			return nil, err
		}

		projects = append(projects, p)
	}

	return projects, nil
}

func load(name string) (Project, error) {
	path, err := path(name)
	if err != nil {
		return Project{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Project{}, fmt.Errorf("read project: %w", err)
	}

	var p Project
	if err := json.Unmarshal(data, &p); err != nil {
		return Project{}, fmt.Errorf("parse %s: %w", path, err)
	}
	p.Name = name

	if err := p.Validate(); err != nil {
		return Project{}, fmt.Errorf("%s: %w", path, err)
	}

	return p, nil
}

func path(name string) (string, error) {
	directory, err := platform.ProjectDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(directory, name+extension), nil
}
