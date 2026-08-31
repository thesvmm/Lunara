package main

import (
	"os"

	"github.com/adtzslowy/Lunara/internal/cli"
)

func main() {
	if err := cli.Run(); err != nil {
		os.Exit(1)
	}
}
