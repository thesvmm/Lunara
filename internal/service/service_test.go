//go:build unix

package service

import (
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/thesvmm/Lunara/internal/platform"
)

// The tests install a copy of the test program as Caddy. LUNARA_FAKE_CADDY
// makes that copy behave like Caddy instead of running the tests.
func TestMain(m *testing.M) {
	switch os.Getenv("LUNARA_FAKE_CADDY") {
	case "":
		os.Exit(m.Run())
	case "fail":
		os.Stderr.WriteString(`{"level":"info","msg":"hello"}` + "\n" + `{"level":"error","msg":"bad Caddyfile"}` + "\n")
		os.Exit(1)
	}

	if os.Args[1] == "start" {
		child := exec.Command(os.Args[0], "run")
		if err := child.Start(); err != nil {
			os.Exit(1)
		}

		pidPath := os.Args[len(os.Args)-1]
		if err := os.WriteFile(pidPath, []byte(strconv.Itoa(child.Process.Pid)), 0644); err != nil {
			os.Exit(1)
		}
		return
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)

	// Do not stay behind if a test fails.
	select {
	case <-stop:
	case <-time.After(30 * time.Second):
	}
}

// setup installs the fake Caddy and returns a service with an unused address.
func setup(t *testing.T, mode string) Service {
	t.Helper()

	t.Setenv("HOME", t.TempDir())
	t.Setenv("LUNARA_FAKE_CADDY", mode)

	runtimeDir, err := platform.RuntimeDir()
	if err != nil {
		t.Fatal(err)
	}

	directory := filepath.Join(runtimeDir, "caddy", "2.1.0")
	if err := os.MkdirAll(directory, 0755); err != nil {
		t.Fatal(err)
	}

	program, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "caddy"), program, 0755); err != nil {
		t.Fatal(err)
	}

	service, found := Find("caddy")
	if !found {
		t.Fatal("caddy service not found")
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	service.address = listener.Addr().String()
	listener.Close()

	return service
}

func TestStartAndStop(t *testing.T) {
	service := setup(t, "run")
	t.Cleanup(func() { service.Stop() })

	first, err := service.Start()
	if err != nil || first == 0 {
		t.Fatalf("start: PID %d, error %v", first, err)
	}

	second, err := service.Start()
	if err != nil || second != first {
		t.Errorf("expected the same process %d, got %d, error %v", first, second, err)
	}

	if restarted, err := service.Restart(); err != nil || !restarted {
		t.Fatalf("restart: %v, error %v", restarted, err)
	}

	if pid, err := service.PID(); err != nil || pid == 0 || pid == first {
		t.Errorf("expected a new process, got %d, error %v", pid, err)
	}

	if stopped, err := service.Stop(); err != nil || !stopped {
		t.Fatalf("stop: %v, error %v", stopped, err)
	}

	if pid, err := service.PID(); err != nil || pid != 0 {
		t.Errorf("expected no process, got %d, error %v", pid, err)
	}

	if stopped, err := service.Stop(); err != nil || stopped {
		t.Errorf("expected nothing to stop, got %v, error %v", stopped, err)
	}

	if restarted, err := service.Restart(); err != nil || restarted {
		t.Errorf("expected nothing to restart, got %v, error %v", restarted, err)
	}
}

func TestStartKeepsCaddyfile(t *testing.T) {
	service := setup(t, "run")
	t.Cleanup(func() { service.Stop() })

	directory, err := service.Dir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(directory, "Caddyfile")
	if err := os.WriteFile(path, []byte("custom"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Start(); err != nil {
		t.Fatal(err)
	}

	if data, err := os.ReadFile(path); err != nil || string(data) != "custom" {
		t.Errorf("Caddyfile was changed: %q, error %v", data, err)
	}
}

func TestStartReportsErrors(t *testing.T) {
	t.Run("caddy fails", func(t *testing.T) {
		expectStartError(t, setup(t, "fail"), "bad Caddyfile")
	})

	t.Run("address in use", func(t *testing.T) {
		service := setup(t, "run")

		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		service.address = listener.Addr().String()

		expectStartError(t, service, "already used")
	})

	t.Run("not installed", func(t *testing.T) {
		service := setup(t, "run")
		t.Setenv("HOME", t.TempDir())

		expectStartError(t, service, "not installed")
	})
}

func expectStartError(t *testing.T, service Service, message string) {
	t.Helper()

	pid, err := service.Start()
	if err == nil || !strings.Contains(err.Error(), message) {
		service.Stop()
		t.Errorf("expected error containing %q, got PID %d, error %v", message, pid, err)
	}
}

// A process ID can be reused by another program, which must not be stopped.
func TestStopIgnoresOtherPrograms(t *testing.T) {
	service := setup(t, "run")

	other := exec.Command("sleep", "30")
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		other.Process.Kill()
		other.Wait()
	})

	path, err := service.pidPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(other.Process.Pid)), 0644); err != nil {
		t.Fatal(err)
	}

	if stopped, err := service.Stop(); err != nil || stopped {
		t.Errorf("expected nothing to stop, got %v, error %v", stopped, err)
	}

	if err := other.Process.Signal(syscall.Signal(0)); err != nil {
		t.Errorf("the other program was stopped: %v", err)
	}
}
