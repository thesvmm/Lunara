package main

import (
	"os"

	"github.com/adtzslowy/Lunara/internal/cli"
	"github.com/adtzslowy/Lunara/internal/ui"
)

func main() {
	if err := cli.Run(); err != nil {
		ui.Error(err.Error())
		os.Exit(1)
	}
}
