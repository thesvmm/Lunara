package cli

import (
	"fmt"

	runtimepkg "github.com/thesvmm/Lunara/internal/runtime"
)

func runtimeCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("runtime command requires a subcommand")
	}

	switch args[0] {
	case "list":
		return listRuntimes()

	case "install":
		if len(args) != 2 {
			return fmt.Errorf("usage: lunara runtime install <name>")
		}

		return installRuntime(args[1])

	default:
		return fmt.Errorf("unknown runtime command: %s", args[0])
	}
}

func listRuntimes() error {
	registry := runtimepkg.NewRegistry()

	fmt.Println("Available Runtimes")
	fmt.Println("────────────────────────────────────────")

	for _, rt := range registry.List() {
		fmt.Printf(
			"%-12s %-8s %s\n",
			rt.Name,
			rt.Version,
			rt.Description,
		)
	}

	return nil
}

func installRuntime(name string) error {
	rt, found := runtimepkg.NewRegistry().Find(name)
	if !found {
		return fmt.Errorf("unknown runtime: %s", name)
	}

	fmt.Printf("Installing %s %s...\n", rt.Name, rt.Version)

	path, err := runtimepkg.Install(rt)
	if err != nil {
		return fmt.Errorf("install %s: %w", rt.Name, err)
	}

	fmt.Printf("✓ %s is installed in %s\n", rt.Name, path)
	return nil
}
