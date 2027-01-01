package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/thesvmm/Lunara/internal/project"
	"github.com/thesvmm/Lunara/internal/service"
)

func projectCommand(args []string) error {
	if len(args) == 0 {
		return errors.New("project command requires a subcommand: add, remove or list")
	}

	switch args[0] {
	case "add":
		if len(args) != 3 {
			return errors.New("usage: lunara project add <name> <port or folder>")
		}
		return addProject(args[1], args[2])

	case "remove":
		if len(args) != 2 {
			return errors.New("usage: lunara project remove <name>")
		}
		return removeProject(args[1])

	case "list":
		return listProjects()

	default:
		return fmt.Errorf("unknown project command: %s", args[0])
	}
}

// addProject adds a project. The target is a port or a folder.
func addProject(name, target string) error {
	p := project.Project{Name: name}

	if port, err := strconv.Atoi(target); err == nil {
		p.Port = port
	} else {
		if p.Folder, err = filepath.Abs(target); err != nil {
			return err
		}

		if info, err := os.Stat(p.Folder); err != nil {
			return fmt.Errorf("find project folder: %w", err)
		} else if !info.IsDir() {
			return fmt.Errorf("%s is not a folder", p.Folder)
		}
	}

	if err := project.Save(p); err != nil {
		return err
	}

	fmt.Printf("✓ http://%s goes to %s\n", p.Host(), describe(p))

	if err := applyProjects(); err != nil {
		return err
	}

	if p.Folder == "" {
		return nil
	}

	return suggestPHP()
}

func describe(p project.Project) string {
	if p.Folder != "" {
		return p.Root()
	}

	return fmt.Sprintf("port %d", p.Port)
}

func suggestPHP() error {
	php, found := service.Find("php")
	if !found {
		return errors.New("php service not found")
	}

	pid, err := php.PID()
	if err != nil {
		return err
	}

	if pid == 0 {
		fmt.Println("Run \"lunara start php\" if the project uses PHP.")
	}

	return nil
}

func removeProject(name string) error {
	if err := project.Remove(name); err != nil {
		return err
	}

	fmt.Printf("✓ %s is removed\n", name)

	return applyProjects()
}

// applyProjects restarts Caddy so that it uses the current projects.
func applyProjects() error {
	caddy, found := service.Find("caddy")
	if !found {
		return errors.New("caddy service not found")
	}

	restarted, err := caddy.Restart()
	if err != nil {
		return fmt.Errorf("restart caddy: %w", err)
	}

	if !restarted {
		fmt.Println("Run \"lunara start caddy\" to use your projects.")
	}

	return nil
}

func listProjects() error {
	projects, err := project.List()
	if err != nil {
		return err
	}

	if len(projects) == 0 {
		fmt.Println("No projects yet. Add one with \"lunara project add <name> <port or folder>\".")
		return nil
	}

	fmt.Println("Projects")
	fmt.Println("────────────────────────────────")

	for _, p := range projects {
		fmt.Printf("%-16s http://%-26s %s\n", p.Name, p.Host(), describe(p))
	}

	return nil
}
