package cli

import (
	"fmt"
	"os"

	"github.com/thesvmm/Lunara/internal/config"
	"github.com/thesvmm/Lunara/internal/platform"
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

	created, err := config.Ensure()
	if err != nil {
		return fmt.Errorf("prepare configuration: %w", err)
	}

	if created {
		fmt.Println("✓ Configuration")
	} else {
		fmt.Println("✓ Configuration (already exists, kept)")
	}

	fmt.Println()
	fmt.Println("Lunara is ready.")

	return nil
}
