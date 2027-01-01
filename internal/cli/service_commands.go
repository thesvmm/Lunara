package cli

import (
	"fmt"

	"github.com/thesvmm/Lunara/internal/service"
)

func startCommand(args []string) error {
	s, err := findService("start", args)
	if err != nil {
		return err
	}

	pid, err := s.Start()
	if err != nil {
		return fmt.Errorf("start %s: %w", s.Name, err)
	}

	return showRunning(s, pid)
}

func restartCommand(args []string) error {
	s, err := findService("restart", args)
	if err != nil {
		return err
	}

	if _, err := s.Stop(); err != nil {
		return fmt.Errorf("stop %s: %w", s.Name, err)
	}

	pid, err := s.Start()
	if err != nil {
		return fmt.Errorf("start %s: %w", s.Name, err)
	}

	return showRunning(s, pid)
}

func showRunning(s service.Service, pid int) error {
	directory, err := s.Dir()
	if err != nil {
		return err
	}

	logPath, err := s.LogPath()
	if err != nil {
		return err
	}

	fmt.Printf("✓ %s is running (PID %d)\n", s.Name, pid)
	fmt.Printf("Configuration  %s\n", directory)
	fmt.Printf("Log            %s\n", logPath)

	return nil
}

func stopCommand(args []string) error {
	s, err := findService("stop", args)
	if err != nil {
		return err
	}

	stopped, err := s.Stop()
	if err != nil {
		return fmt.Errorf("stop %s: %w", s.Name, err)
	}

	if stopped {
		fmt.Printf("✓ %s is stopped\n", s.Name)
	} else {
		fmt.Printf("%s is not running\n", s.Name)
	}

	return nil
}

func statusCommand() error {
	fmt.Println("Services")
	fmt.Println("────────────────────────────────")

	for _, s := range service.List() {
		pid, err := s.PID()
		if err != nil {
			return err
		}

		status := "stopped"
		if pid != 0 {
			status = fmt.Sprintf("✓ running (PID %d)", pid)
		}

		fmt.Printf("%-12s %s\n", s.Name, status)
	}

	return nil
}

func findService(command string, args []string) (service.Service, error) {
	if len(args) != 1 {
		return service.Service{}, fmt.Errorf("usage: lunara %s <service>", command)
	}

	s, found := service.Find(args[0])
	if !found {
		return service.Service{}, fmt.Errorf("unknown service: %s", args[0])
	}

	return s, nil
}
