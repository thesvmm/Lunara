package cli

import (
	"fmt"

	runtimepkg "github.com/adtzslowy/Lunara/internal/runtime"
)

func runtimeCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("runtime command requires a subcommand")
	}

	switch args[0] {
	case "list":
		return listRuntimes()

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
