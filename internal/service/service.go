package service

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/thesvmm/Lunara/internal/platform"
	"github.com/thesvmm/Lunara/internal/runtime"
)

// A database can need some time to save its data.
const stopTimeout = 30 * time.Second

// Service is a runtime that runs in the background.
type Service struct {
	Name       string
	executable string // in the folder of the installed version
	address    string // the TCP address, if it has one

	// title is what the process name starts with if the program changes it.
	// The path of the service folder follows.
	title string

	// launch starts the program. It returns once the program is ready.
	launch func(program string, f files) error
}

// files are the paths and the address that a service uses.
type files struct {
	directory, log, pid, address string
}

var services = []Service{
	{Name: "caddy", executable: "caddy", address: "localhost:80", launch: launchCaddy},
	{Name: "php", executable: "php-fpm", title: "php-fpm: master process (", launch: launchPHP},
	{Name: "mysql", executable: "bin/mysqld", address: "127.0.0.1:3306", launch: launchMySQL},
}

func List() []Service {
	return services
}

func Find(name string) (Service, bool) {
	for _, service := range services {
		if service.Name == name {
			return service, true
		}
	}

	return Service{}, false
}

// Start starts the service and returns its process ID. It does nothing if the
// service is already running.
func (s Service) Start() (int, error) {
	pid, err := s.PID()
	if err != nil || pid != 0 {
		return pid, err
	}

	program, err := s.program()
	if err != nil {
		return 0, err
	}

	// Caddy can share a port with another Caddy, so it does not report this.
	if s.address != "" {
		if connection, err := net.DialTimeout("tcp", s.address, time.Second); err == nil {
			connection.Close()
			return 0, fmt.Errorf("%s is already used by another program", s.address)
		}
	}

	f, err := s.files()
	if err != nil {
		return 0, err
	}

	for _, directory := range []string{f.directory, filepath.Dir(f.log)} {
		if err := os.MkdirAll(directory, 0755); err != nil {
			return 0, fmt.Errorf("create service directory: %w", err)
		}
	}

	if err := s.launch(program, f); err != nil {
		return 0, err
	}

	pid, err = s.PID()
	if err == nil && pid == 0 {
		err = fmt.Errorf("%s stopped right after it started", s.Name)
	}

	return pid, err
}

// Stop asks the service to stop and waits until it has. It reports whether the
// service was running.
func (s Service) Stop() (bool, error) {
	pid, err := s.PID()
	if err != nil || pid == 0 {
		return false, err
	}

	if err := terminate(pid); err != nil {
		return true, fmt.Errorf("stop process %d: %w", pid, err)
	}

	for deadline := time.Now().Add(stopTimeout); time.Now().Before(deadline); {
		if running, err := s.owns(pid); err != nil || !running {
			return true, err
		}

		time.Sleep(50 * time.Millisecond)
	}

	return true, fmt.Errorf("process %d is still running after %s", pid, stopTimeout)
}

// Restart restarts the service if it is running. It reports whether it was.
func (s Service) Restart() (bool, error) {
	stopped, err := s.Stop()
	if err != nil || !stopped {
		return stopped, err
	}

	_, err = s.Start()

	return true, err
}

// PID returns the process ID of the service, or 0 if it is not running.
func (s Service) PID() (int, error) {
	f, err := s.files()
	if err != nil {
		return 0, err
	}

	data, err := os.ReadFile(f.pid)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read process ID: %w", err)
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0, nil
	}

	if running, err := s.owns(pid); err != nil || !running {
		return 0, err
	}

	return pid, nil
}

// owns reports whether the process runs a program installed by Lunara. After a
// restart, the process ID in an old file can belong to something else.
func (s Service) owns(pid int) (bool, error) {
	command, err := processCommand(pid)
	if err != nil {
		return false, err
	}

	runtimeDir, err := platform.RuntimeDir()
	if err != nil {
		return false, err
	}

	separator := string(filepath.Separator)
	if strings.HasPrefix(command, filepath.Join(runtimeDir, s.Name)+separator) {
		return true, nil
	}

	directory, err := s.Dir()
	if err != nil {
		return false, err
	}

	return s.title != "" && strings.HasPrefix(command, s.title+directory+separator), nil
}

// Dir returns the folder with the configuration of the service.
func (s Service) Dir() (string, error) {
	serviceDir, err := platform.ServiceDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(serviceDir, s.Name), nil
}

func (s Service) LogPath() (string, error) {
	logDir, err := platform.LogDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(logDir, s.Name+".log"), nil
}

func (s Service) files() (files, error) {
	directory, err := s.Dir()
	if err != nil {
		return files{}, err
	}

	log, err := s.LogPath()
	if err != nil {
		return files{}, err
	}

	return files{
		directory: directory,
		log:       log,
		pid:       filepath.Join(directory, s.Name+".pid"),
		address:   s.address,
	}, nil
}

// program returns the path of the newest installed version.
func (s Service) program() (string, error) {
	versions, err := runtime.Installed(s.Name)
	if err != nil {
		return "", err
	}

	if len(versions) == 0 {
		return "", fmt.Errorf("%s is not installed, run \"lunara runtime install %s\"", s.Name, s.Name)
	}

	runtimeDir, err := platform.RuntimeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(runtimeDir, s.Name, versions[0], filepath.FromSlash(s.executable)), nil
}
