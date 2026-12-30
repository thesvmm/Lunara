package main

import (
	"os"

	"github.com/thesvmm/Lunara/internal/cli"
	"github.com/thesvmm/Lunara/internal/ui"
)

func main() {
	if err := cli.Run(); err != nil {
		ui.Error(err.Error())
		os.Exit(1)
	}
}
