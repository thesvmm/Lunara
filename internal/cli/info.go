package cli

import (
	"fmt"

	"github.com/adtzslowy/Lunara/internal/platform"
)

func info() error {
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

	fmt.Printf(`Lunara %s

System
────────────────────────────────
OS             %s
Architecture   %s
Home           %s
Lunara Home    %s
Config         %s
`,
		Version,
		system.OS,
		system.Architecture,
		home,
		lunaraHome,
		configPath,
	)

	return nil
}
