package service

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// Programs such as mysql and PHP look here if the host is "localhost".
	mysqlSocket = "/tmp/mysql.sock"

	defaultMySQLSettings = `# Settings for MySQL. Run "lunara restart mysql" after you change them.
# Lunara always sets the folders, the address and the port.

[mysqld]
# Do not log every change. Only copies of this database on other servers and
# restoring to a point in time need that.
skip-log-bin
`
)

// launchMySQL runs MySQL, and creates an empty database the first time. Only
// this computer can connect, because the user "root" has no password.
func launchMySQL(program string, f files) error {
	host, port, err := net.SplitHostPort(f.address)
	if err != nil {
		return err
	}

	settings := filepath.Join(f.directory, "my.cnf")
	if _, err := os.Stat(settings); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(settings, []byte(defaultMySQLSettings), 0644); err != nil {
			return fmt.Errorf("create my.cnf: %w", err)
		}
	}

	// --defaults-file must be the first option.
	options := []string{
		"--defaults-file=" + settings,
		"--basedir=" + filepath.Dir(filepath.Dir(program)),
	}

	data := filepath.Join(f.directory, "data")
	if _, err := os.Stat(data); errors.Is(err, fs.ErrNotExist) {
		if err := createMySQLData(program, options, data, f); err != nil {
			return fmt.Errorf("create database: %w", err)
		}
	} else if err != nil {
		return err
	}

	command := exec.Command(program, append(options,
		"--datadir="+data,
		"--pid-file="+f.pid,
		"--socket="+mysqlSocket,
		"--bind-address="+host,
		"--port="+port,
		"--mysqlx=OFF",
	)...)

	return runUntilReady(command, f, func() bool { return mysqlReady(f.address) }, mysqlError)
}

// createMySQLData uses a temporary folder, so that a failure does not leave
// incomplete data behind.
func createMySQLData(program string, options []string, data string, f files) error {
	temporary := data + ".new"
	if err := os.RemoveAll(temporary); err != nil {
		return err
	}
	if err := os.Mkdir(temporary, 0700); err != nil {
		return err
	}
	defer os.RemoveAll(temporary)

	command := exec.Command(program, append(options,
		"--initialize-insecure",
		"--datadir="+temporary,
	)...)

	if err := run(command, f, mysqlError); err != nil {
		return err
	}

	return os.Rename(temporary, data)
}

// mysqlReady reports whether MySQL greets new connections. It opens its port
// earlier than that.
func mysqlReady(address string) bool {
	connection, err := net.DialTimeout("tcp", address, time.Second)
	if err != nil {
		return false
	}
	defer connection.Close()

	connection.SetReadDeadline(time.Now().Add(time.Second))
	_, err = connection.Read(make([]byte, 1))

	return err == nil
}

// mysqlError returns the first error in a MySQL log. Each line looks like:
// 2027-01-01T12:00:00.000000Z 0 [ERROR] [MY-010119] [Server] Aborting
func mysqlError(log io.Reader) string {
	scanner := bufio.NewScanner(log)
	for scanner.Scan() {
		if _, message, found := strings.Cut(scanner.Text(), " [ERROR] "); found {
			// Keep the message without the code and the component.
			if parts := strings.SplitN(message, "] ", 3); len(parts) == 3 {
				return parts[2]
			}

			return message
		}

		// The system could not start the program, for example because a library
		// is missing or macOS is too old.
		line := scanner.Text()
		if strings.HasPrefix(line, "dyld[") || strings.Contains(line, "error while loading shared libraries") {
			return line
		}
	}

	return ""
}
