package service

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	fpmTemplate = `; Lunara replaces this file. Change php.ini for your own settings.

[global]
pid = "%[1]s"
error_log = "%[2]s"

[lunara]
listen = "%[3]s"
pm = ondemand
pm.max_children = 10
clear_env = no
php_admin_value[error_log] = "%[2]s"
`

	defaultPHPIni = `; Settings for websites. Run "lunara restart php" after you change them.

display_errors = On
error_reporting = E_ALL
log_errors = On
memory_limit = 256M
upload_max_filesize = 64M
post_max_size = 64M
`
)

// launchPHP runs PHP-FPM, which returns once it accepts connections or has
// failed.
func launchPHP(program string, f files) error {
	socket, err := phpSocket()
	if err != nil {
		return err
	}

	// PHP-FPM is not running here, but if it was killed, one of its workers can
	// still use the socket. PHP-FPM would then refuse to start.
	if err := os.Remove(socket); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove old socket: %w", err)
	}

	config := filepath.Join(f.directory, "php-fpm.conf")
	content := fmt.Sprintf(fpmTemplate, f.pid, f.log, socket)
	if err := os.WriteFile(config, []byte(content), 0644); err != nil {
		return fmt.Errorf("write PHP-FPM configuration: %w", err)
	}

	ini := filepath.Join(f.directory, "php.ini")
	if _, err := os.Stat(ini); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(ini, []byte(defaultPHPIni), 0644); err != nil {
			return fmt.Errorf("create php.ini: %w", err)
		}
	}

	command := exec.Command(program, "--daemonize", "--fpm-config", config, "-c", ini)

	return run(command, f, phpError)
}

// phpSocket returns the path where Caddy reaches PHP-FPM. Unlike a port, it
// cannot be in use by another program.
func phpSocket() (string, error) {
	directory, err := Service{Name: "php"}.Dir()
	if err != nil {
		return "", err
	}

	return filepath.Join(directory, "php.sock"), nil
}

// phpError returns the first error in a PHP-FPM log. Each line looks like:
// [01-Jan-2027 11:53:48] ERROR: unknown entry 'foo'
func phpError(log io.Reader) string {
	scanner := bufio.NewScanner(log)
	for scanner.Scan() {
		for _, level := range []string{"] ERROR: ", "] ALERT: "} {
			if _, message, found := strings.Cut(scanner.Text(), level); found {
				return message
			}
		}
	}

	return ""
}
