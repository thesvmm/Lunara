package service

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// launchCaddy uses "caddy start", which returns once Caddy has loaded its
// configuration or has failed.
func launchCaddy(program string, s Service) error {
	directory, err := s.Dir()
	if err != nil {
		return err
	}

	logPath, err := s.LogPath()
	if err != nil {
		return err
	}

	pidPath, err := s.pidPath()
	if err != nil {
		return err
	}

	for _, path := range []string{directory, filepath.Dir(logPath)} {
		if err := os.MkdirAll(path, 0755); err != nil {
			return fmt.Errorf("create service directory: %w", err)
		}
	}

	caddyfile, err := writeCaddyfiles(directory)
	if err != nil {
		return err
	}

	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	defer log.Close()

	start, err := log.Seek(0, io.SeekEnd)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}

	command := exec.Command(program, "start",
		"--config", caddyfile, "--adapter", "caddyfile", "--pidfile", pidPath)
	command.Dir = directory
	command.Stdout = log
	command.Stderr = log
	detach(command)

	if err := command.Run(); err != nil {
		if reason := caddyError(io.NewSectionReader(log, start, 1<<20)); reason != "" {
			return errors.New(reason)
		}

		return fmt.Errorf("start caddy: %w, see %s", err, logPath)
	}

	return nil
}

// caddyError returns the first error in a Caddy log.
func caddyError(log io.Reader) string {
	scanner := bufio.NewScanner(log)
	for scanner.Scan() {
		var entry struct{ Level, Msg string }
		if json.Unmarshal(scanner.Bytes(), &entry) == nil && entry.Level == "error" {
			return entry.Msg
		}
	}

	return ""
}
