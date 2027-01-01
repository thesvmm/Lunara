package service

import (
	"bufio"
	"encoding/json"
	"io"
	"os/exec"
)

// launchCaddy uses "caddy start", which returns once Caddy has loaded its
// configuration or has failed.
func launchCaddy(program string, f files) error {
	caddyfile, err := writeCaddyfiles(f.directory)
	if err != nil {
		return err
	}

	command := exec.Command(program, "start",
		"--config", caddyfile, "--adapter", "caddyfile", "--pidfile", f.pid)

	return run(command, f, caddyError)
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
