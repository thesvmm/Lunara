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

const stopTimeout = 10 * time.Second

// Service is a runtime that runs in the background.
type Service struct {
	Name    string
	address string

	// launch starts the program. It returns once the program is ready.
	launch func(program string, s Service) error
}

var services = []Service{
	{Name: "caddy", address: "localhost:80", launch: launchCaddy},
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
	if connection, err := net.DialTimeout("tcp", s.address, time.Second); err == nil {
		connection.Close()
		return 0, fmt.Errorf("%s is already used by another program", s.address)
	}

	if err := s.launch(program, s); err != nil {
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
	path, err := s.pidPath()
	if err != nil {
		return 0, err
	}

	data, err := os.ReadFile(path)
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

	prefix := filepath.Join(runtimeDir, s.Name) + string(filepath.Separator)

	return strings.HasPrefix(command, prefix), nil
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

func (s Service) pidPath() (string, error) {
	directory, err := s.Dir()
	if err != nil {
		return "", err
	}

	return filepath.Join(directory, s.Name+".pid"), nil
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

	return filepath.Join(runtimeDir, s.Name, versions[0], s.Name), nil
}
