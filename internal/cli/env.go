package cli

import (
	"fmt"
	"strings"

	"github.com/thesvmm/Lunara/internal/platform"
	runtimepkg "github.com/thesvmm/Lunara/internal/runtime"
)

func envCommand(args []string) error {
	shell := "sh"
	if platform.Detect().OS == "windows" {
		shell = "powershell"
	}

	if len(args) > 0 {
		shell = args[0]
	}

	directories, err := runtimepkg.NewRegistry().PathDirectories()
	if err != nil {
		return err
	}

	script, err := envScript(shell, directories)
	if err != nil {
		return err
	}

	fmt.Print(script)

	return nil
}

func envScript(shell string, directories []string) (string, error) {
	var script strings.Builder

	switch shell {
	case "sh", "bash", "zsh":
		script.WriteString("# Add this line to ~/.bashrc or ~/.zshrc:\n")
		script.WriteString("#   eval \"$(lunara env)\"\n")

		for _, directory := range directories {
			quoted := "'" + strings.ReplaceAll(directory, "'", `'\''`) + "'"
			fmt.Fprintf(&script, "export PATH=%s:\"$PATH\"\n", quoted)
		}

	case "powershell":
		script.WriteString("# Add this line to your $PROFILE file:\n")
		script.WriteString("#   lunara env | Out-String | Invoke-Expression\n")

		for _, directory := range directories {
			quoted := "'" + strings.ReplaceAll(directory, "'", "''") + "'"
			fmt.Fprintf(&script, "$env:PATH = %s + [IO.Path]::PathSeparator + $env:PATH\n", quoted)
		}

	default:
		return "", fmt.Errorf("unknown shell: %s (use sh, bash, zsh or powershell)", shell)
	}

	return script.String(), nil
}
