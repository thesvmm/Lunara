package service

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const readyTimeout = 60 * time.Second

// run runs a command until it ends. If it fails, findError gets what the
// command wrote to the log.
func run(command *exec.Cmd, f files, findError func(io.Reader) string) error {
	return runLogged(command, f, findError, command.Run)
}

// runUntilReady starts a program that stays in the foreground, and leaves it
// running once it is ready.
func runUntilReady(command *exec.Cmd, f files, ready func() bool, findError func(io.Reader) string) error {
	return runLogged(command, f, findError, func() error {
		if err := command.Start(); err != nil {
			return err
		}

		ended := make(chan error, 1)
		go func() { ended <- command.Wait() }()

		timeout := time.After(readyTimeout)
		for !ready() {
			select {
			case err := <-ended:
				if err == nil {
					err = errors.New("the program stopped")
				}
				return err

			case <-timeout:
				terminate(command.Process.Pid)
				return fmt.Errorf("the program is not ready after %s", readyTimeout)

			case <-time.After(100 * time.Millisecond):
			}
		}

		return nil
	})
}

func runLogged(command *exec.Cmd, f files, findError func(io.Reader) string, run func() error) error {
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

	if err := run(); err != nil {
		if reason := findError(io.NewSectionReader(log, start, 1<<20)); reason != "" {
			return errors.New(reason)
		}

		return fmt.Errorf("%w, see %s", err, f.log)
	}

	return nil
}
