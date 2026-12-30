//go:build unix

package service

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// detach keeps the program running after the terminal is closed.
func detach(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

func terminate(pid int) error {
	return syscall.Kill(pid, syscall.SIGTERM)
}

// processCommand returns the command line of a process, or "" if there is no
// such process.
func processCommand(pid int) (string, error) {
	output, err := exec.Command("ps", "-ww", "-o", "args=", "-p", strconv.Itoa(pid)).Output()

	// ps exits with an error if the process does not exist.
	if _, isExit := errors.AsType[*exec.ExitError](err); isExit {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("check process %d: %w", pid, err)
	}

	return strings.TrimSpace(string(output)), nil
}
