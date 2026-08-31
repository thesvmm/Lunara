package cli

import "fmt"

func version() error {
	fmt.Printf("%s %s\n", Name, Version)
	return nil
}
