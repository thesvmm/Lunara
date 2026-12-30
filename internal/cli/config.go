package cli

import (
	"fmt"

	"github.com/thesvmm/Lunara/internal/config"
	"github.com/thesvmm/Lunara/internal/platform"
)

func configCommand(args []string) error {
	if len(args) == 0 {
		return showConfig()
	}

	switch args[0] {
	case "path":
		return showConfigPath()

	case "show":
		return showConfig()

	case "init":
		return initializeConfig()

	default:
		return fmt.Errorf("unknown config command: %s", args[0])
	}
}

func showConfig() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	fmt.Println("Lunara Configuration")
	fmt.Println("────────────────────────────────")
	fmt.Printf("Version       %d\n", cfg.Version)
	fmt.Printf("Proxy         %s\n", cfg.Proxy.Provider)

	return nil
}

func showConfigPath() error {
	path, err := platform.ConfigPath()
	if err != nil {
		return err
	}

	fmt.Println(path)

	return nil
}

func initializeConfig() error {
	created, err := config.Ensure()
	if err != nil {
		return err
	}

	if created {
		fmt.Println("✓ Configuration")
	} else {
		fmt.Println("Configuration already exists")
	}

	return nil
}
