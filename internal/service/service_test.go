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

// The tests install a copy of the test program as each service.
// LUNARA_FAKE makes that copy behave like them instead of running the tests.
func TestMain(m *testing.M) {
	switch os.Getenv("LUNARA_FAKE") {
	case "":
		os.Exit(m.Run())
	case "fail":
		os.Stderr.WriteString(`{"level":"info","msg":"hello"}` + "\n" + `{"level":"error","msg":"bad configuration"}` + "\n")
		os.Stderr.WriteString("[01-Jan-2027 11:53:48] NOTICE: hello\n[01-Jan-2027 11:53:48] ERROR: bad configuration\n")
		os.Stderr.WriteString("2027-01-01T12:00:00Z 0 [System] [MY-1] [Server] hello\n2027-01-01T12:00:00Z 0 [ERROR] [MY-2] [Server] bad configuration\n")
		os.Exit(1)
	}

	if filepath.Base(os.Args[0]) == "mysqld" {
		fakeMySQL()
		return
	}

	if os.Args[1] != "run" {
		child := exec.Command(os.Args[0], "run")
		if err := child.Start(); err != nil {
			os.Exit(1)
		}

		// Both programs run in the service folder, which has the PID file.
		name := strings.TrimSuffix(filepath.Base(os.Args[0]), "-fpm")
		if err := os.WriteFile(name+".pid", []byte(strconv.Itoa(child.Process.Pid)), 0644); err != nil {
			os.Exit(1)
		}
		return
	}

	waitForStop()
}

// fakeMySQL stays in the foreground and only starts if there is data.
func fakeMySQL() {
	options := make(map[string]string)
	for _, argument := range os.Args[1:] {
		name, value, _ := strings.Cut(argument, "=")
		options[name] = value
	}

	table := filepath.Join(options["--datadir"], "table")
	if _, isNew := options["--initialize-insecure"]; isNew {
		if err := os.WriteFile(table, nil, 0644); err != nil {
			os.Exit(1)
		}
		return
	}
	if _, err := os.Stat(table); err != nil {
		os.Exit(1)
	}

	listener, err := net.Listen("tcp", net.JoinHostPort(options["--bind-address"], options["--port"]))
	if err != nil {
		os.Exit(1)
	}
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			connection.Write([]byte("hello"))
			connection.Close()
		}
	}()

	if err := os.WriteFile(options["--pid-file"], []byte(strconv.Itoa(os.Getpid())), 0644); err != nil {
		os.Exit(1)
	}

	waitForStop()
}

func waitForStop() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)

	// Do not stay behind if a test fails.
	select {
	case <-stop:
	case <-time.After(30 * time.Second):
	}
}

// setup installs the fake program and returns a service that does not use the
// real address.
func setup(t *testing.T, name, mode string) Service {
	t.Helper()

	t.Setenv("HOME", t.TempDir())
	t.Setenv("LUNARA_FAKE", mode)

	service, found := Find(name)
	if !found {
		t.Fatalf("%s service not found", name)
	}

	runtimeDir, err := platform.RuntimeDir()
	if err != nil {
		t.Fatal(err)
	}

	directory := filepath.Join(runtimeDir, name, "2.1.0")
	path := filepath.Join(directory, service.executable)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}

	program, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, program, 0755); err != nil {
		t.Fatal(err)
	}

	if service.address != "" {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		service.address = listener.Addr().String()
		listener.Close()
	}

	return service
}

func TestStartAndStop(t *testing.T) {
	for _, s := range List() {
		t.Run(s.Name, func(t *testing.T) {
			testStartAndStop(t, setup(t, s.Name, "run"))
		})
	}
}

func testStartAndStop(t *testing.T, service Service) {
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
	service := setup(t, "caddy", "run")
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

// If PHP-FPM is killed, a worker can keep the old socket in use.
func TestStartRemovesOldPHPSocket(t *testing.T) {
	service := setup(t, "php", "run")
	t.Cleanup(func() { service.Stop() })

	socket, err := phpSocket()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(socket), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(socket, nil, 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Start(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(socket); err == nil {
		t.Error("the old socket was not removed")
	}
}

func TestStartReportsErrors(t *testing.T) {
	t.Run("caddy fails", func(t *testing.T) {
		expectStartError(t, setup(t, "caddy", "fail"), "bad configuration")
	})

	t.Run("php fails", func(t *testing.T) {
		expectStartError(t, setup(t, "php", "fail"), "bad configuration")
	})

	t.Run("mysql fails", func(t *testing.T) {
		service := setup(t, "mysql", "fail")
		expectStartError(t, service, "bad configuration")

		// A failure must not leave data behind that looks complete.
		f, err := service.files()
		if err != nil {
			t.Fatal(err)
		}
		if left, _ := filepath.Glob(filepath.Join(f.directory, "data*")); len(left) > 0 {
			t.Errorf("data left behind: %v", left)
		}
	})

	t.Run("address in use", func(t *testing.T) {
		service := setup(t, "caddy", "run")

		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		service.address = listener.Addr().String()

		expectStartError(t, service, "already used")
	})

	t.Run("not installed", func(t *testing.T) {
		service := setup(t, "caddy", "run")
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
	service := setup(t, "caddy", "run")

	other := exec.Command("sleep", "30")
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		other.Process.Kill()
		other.Wait()
	})

	f, err := service.files()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(f.directory, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.pid, []byte(strconv.Itoa(other.Process.Pid)), 0644); err != nil {
		t.Fatal(err)
	}

	if stopped, err := service.Stop(); err != nil || stopped {
		t.Errorf("expected nothing to stop, got %v, error %v", stopped, err)
	}

	if err := other.Process.Signal(syscall.Signal(0)); err != nil {
		t.Errorf("the other program was stopped: %v", err)
	}
}
