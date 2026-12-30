package runtime

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/thesvmm/Lunara/internal/platform"
)

// Installed returns the installed versions of a runtime, newest first.
func Installed(name string) ([]string, error) {
	runtimeDir, err := platform.RuntimeDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(filepath.Join(runtimeDir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read installed versions: %w", err)
	}

	var versions []string
	for _, entry := range entries {
		// Hidden folders are unfinished installations.
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			versions = append(versions, entry.Name())
		}
	}

	slices.SortFunc(versions, func(a, b string) int {
		return slices.Compare(versionNumbers(b), versionNumbers(a))
	})

	return versions, nil
}

// PathDirectories returns the folders to add to PATH: one for the newest
// installed version of each runtime.
func (r *Registry) PathDirectories() ([]string, error) {
	runtimeDir, err := platform.RuntimeDir()
	if err != nil {
		return nil, err
	}

	var directories []string
	for _, rt := range r.runtimes {
		versions, err := Installed(rt.Name)
		if err != nil {
			return nil, err
		}
		if len(versions) == 0 {
			continue
		}

		directory := filepath.Join(runtimeDir, rt.Name, versions[0])

		// Some runtimes, such as Caddy, have their programs in the top folder.
		if info, err := os.Stat(filepath.Join(directory, "bin")); err == nil && info.IsDir() {
			directory = filepath.Join(directory, "bin")
		}

		directories = append(directories, directory)
	}

	return directories, nil
}

// versionNumbers turns "22.10.0" into [22 10 0], so 22.10.0 sorts after 22.9.0.
func versionNumbers(version string) []int {
	var numbers []int
	for part := range strings.SplitSeq(version, ".") {
		number, _ := strconv.Atoi(part)
		numbers = append(numbers, number)
	}

	return numbers
}
