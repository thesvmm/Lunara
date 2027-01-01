package service

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// run runs a command that starts a program in the background. If it fails,
// findError gets what the command wrote to the log.
func run(command *exec.Cmd, f files, findError func(io.Reader) string) error {
	log, err := os.OpenFile(f.log, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	defer log.Close()

	start, err := log.Seek(0, io.SeekEnd)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}

	command.Dir = f.directory
	command.Stdout = log
	command.Stderr = log
	detach(command)

	if err := command.Run(); err != nil {
		if reason := findError(io.NewSectionReader(log, start, 1<<20)); reason != "" {
			return errors.New(reason)
		}

		return fmt.Errorf("%w, see %s", err, f.log)
	}

	return nil
}
