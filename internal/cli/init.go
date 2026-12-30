package cli

import (
	"fmt"
	"os"

	"github.com/adtzslowy/Lunara/internal/config"
	"github.com/adtzslowy/Lunara/internal/platform"
)

func initLunara() error {
	directories, err := platform.Directories()
	if err != nil {
		return err
	}

	fmt.Println("Initializing Lunara...")
	fmt.Println()

	for _, directory := range directories {
		if err := os.MkdirAll(directory, 0755); err != nil {
			return fmt.Errorf("create directory %s: %w", directory, err)
		}

		fmt.Printf("✓ %s\n", directory)
	}

	if config.Exists() {
		fmt.Println("✓ Configuration (already exists, kept)")
	} else {
		if err := config.Save(config.Default()); err != nil {
			return fmt.Errorf("create configuration: %w", err)
		}

		fmt.Println("✓ Configuration")
	}

	fmt.Println()
	fmt.Println("Lunara is ready.")

	return nil
}
