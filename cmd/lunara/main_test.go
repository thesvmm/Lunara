package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("LUNARA_TEST_RUN_MAIN") == "1" {
		main()
		return
	}

	os.Exit(m.Run())
}

func TestUnknownCommandPrintError(t *testing.T) {
	cmd := exec.Command(os.Args[0], "foo")
	cmd.Env = append(os.Environ(), "LUNARA_TEST_RUN_MAIN=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	var exitErr *exec.ExitError

	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got: %v", err)
	}

	if !strings.Contains(stderr.String(), "unknown command: foo") {
		t.Errorf("error message missing from stderr: %q", stderr.String())
	}

	if stdout.Len() != 0 {
		t.Errorf("expected empty stdout, got: %q", stdout.String())
	}
}
