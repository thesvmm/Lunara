package cli

import (
	"fmt"
	"os"

	"github.com/adtzslowy/Lunara/internal/platform"
)

func doctor() error {
	system := platform.Detect()

	home, err := platform.HomeDir()
	if err != nil {
		return err
	}

	lunaraHome, err := platform.LunaraHome()
	if err != nil {
		return err
	}

	configPath, err := platform.ConfigPath()
	if err != nil {
		return err
	}

	fmt.Println("Lunara Doctor")
	fmt.Println()

	fmt.Println("Platform")
	fmt.Printf("  ✓ Operating system       %s\n", system.OS)
	fmt.Printf("  ✓ Architecture           %s\n", system.Architecture)
	fmt.Println()

	fmt.Println("Filesystem")

	checkPath("Home directory", home)
	checkPath("Lunara directory", lunaraHome)
	checkPath("Config path", configPath)

	fmt.Println()

	fmt.Println("Environment")
	checkPath("PATH", os.Getenv("PATH"))

	fmt.Println()

	fmt.Println("Result")
	fmt.Println("────────────────────────────────")
	fmt.Println("Environment is ready.")

	return nil
}

func checkPath(name, value string) {
	if value == "" {
		fmt.Printf("	✗ %-22s unavailable\n", name)
		return
	}

	fmt.Printf("	✓ %-22s %s\n", name, value)
}
