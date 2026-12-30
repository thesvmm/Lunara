package cli

import (
	"strings"
	"testing"
)

func TestEnvScriptQuotesDirectories(t *testing.T) {
	tests := map[string]string{
		"sh":         `export PATH='/home/o'\''neil/$x/bin':"$PATH"`,
		"powershell": `$env:PATH = '/home/o''neil/$x/bin' + [IO.Path]::PathSeparator + $env:PATH`,
	}

	for shell, want := range tests {
		t.Run(shell, func(t *testing.T) {
			script, err := envScript(shell, []string{"/home/o'neil/$x/bin"})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(script, want+"\n") {
				t.Errorf("expected line %s, got:\n%s", want, script)
			}
		})
	}
}

func TestEnvScriptRejectsUnknownShell(t *testing.T) {
	if _, err := envScript("foo", nil); err == nil {
		t.Error("expected an error, got nil")
	}
}
