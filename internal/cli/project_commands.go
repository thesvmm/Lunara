package cli

import (
	"errors"
	"fmt"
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
			return errors.New("usage: lunara project add <name> <port>")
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

func addProject(name, port string) error {
	number, err := strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("invalid port %q", port)
	}

	p := project.Project{Name: name, Port: number}
	if err := project.Save(p); err != nil {
		return err
	}

	fmt.Printf("✓ http://%s goes to port %d\n", p.Host(), p.Port)

	return applyProjects()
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
		fmt.Println("No projects yet. Add one with \"lunara project add <name> <port>\".")
		return nil
	}

	fmt.Println("Projects")
	fmt.Println("────────────────────────────────")

	for _, p := range projects {
		fmt.Printf("%-16s port %-6d http://%s\n", p.Name, p.Port, p.Host())
	}

	return nil
}
