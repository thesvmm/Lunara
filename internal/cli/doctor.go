package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/adtzslowy/Lunara/internal/config"
	"github.com/adtzslowy/Lunara/internal/platform"
)

func doctor() error {
	system := platform.Detect()

	home, err := platform.HomeDir()
	if err != nil {
		return err
	}

	directories, err := platform.Directories()
	if err != nil {
		return err
	}

	configPath, err := platform.ConfigPath()
	if err != nil {
		return err
	}

	problems := 0

	check := func(name, value string, err error) {
		if err == nil {
			fmt.Printf("  ✓ %-22s %s\n", name, value)
			return
		}

		problems++

		if errors.Is(err, fs.ErrNotExist) {
			fmt.Printf("  ✗ %-22s not found, run \"lunara init\"\n", name)
			return
		}

		fmt.Printf("  ✗ %-22s %v\n", name, err)
	}

	fmt.Println("Lunara Doctor")
	fmt.Println()

	fmt.Println("Platform")
	check("Operating system", system.OS, nil)
	check("Architecture", system.Architecture, nil)
	fmt.Println()

	fmt.Println("Filesystem")
	check("Home directory", home, checkDirectory(home))

	for _, directory := range directories {
		check(filepath.Base(directory), directory, checkDirectory(directory))
	}

	fmt.Println()

	fmt.Println("Configuration")
	_, err = config.Load()
	check("config.json", configPath, err)
	fmt.Println()

	fmt.Println("Result")
	fmt.Println("────────────────────────────────")

	if problems > 0 {
		fmt.Println("Environment is not ready.")
		return fmt.Errorf("%d problem(s) found", problems)
	}

	fmt.Println("Environment is ready.")

	return nil
}

func checkDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}

	return nil
}
