package runtime

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/thesvmm/Lunara/internal/platform"
)

var (
	nodeBaseURL  = "https://nodejs.org/dist"
	caddyBaseURL = "https://github.com/caddyserver/caddy/releases/download"

	// The Go module proxy knows the newest version of each major version.
	caddyVersionURL = "https://proxy.golang.org/github.com/caddyserver/caddy"
)

// Artifact is a downloadable archive. Runtime.Version holds the exact version.
type Artifact struct {
	Runtime      Runtime
	OS           string
	Architecture string
	URL          string
	Checksum     string // SHA-256 or SHA-512, hex encoded
	TopDirectory bool   // the archive has everything inside one folder
}

func Resolve(rt Runtime) (Artifact, error) {
	system := platform.Detect()

	switch rt.Name {
	case "node":
		return resolveNode(rt, system)
	case "caddy":
		return resolveCaddy(rt, system)
	default:
		return Artifact{}, fmt.Errorf("installing %s is not supported yet", rt.Name)
	}
}

func resolveNode(rt Runtime, system platform.Info) (Artifact, error) {
	osName := system.OS
	if osName == "windows" {
		osName = "win"
	}

	architecture := system.Architecture
	if architecture == "amd64" {
		architecture = "x64"
	}

	checksums, err := readChecksums(fmt.Sprintf("%s/latest-v%s.x/SHASUMS256.txt", nodeBaseURL, rt.Version))
	if err != nil {
		return Artifact{}, fmt.Errorf("find node %s: %w", rt.Version, err)
	}

	// The file name has the exact version, such as node-v22.24.0-linux-x64.tar.gz
	suffix := "-" + osName + "-" + architecture + archiveExtension(system)

	for file, checksum := range checksums {
		version, isNode := strings.CutPrefix(file, "node-v")
		version, isMatch := strings.CutSuffix(version, suffix)
		if !isNode || !isMatch {
			continue
		}

		rt.Version = version
		artifact := Artifact{
			Runtime:      rt,
			OS:           system.OS,
			Architecture: system.Architecture,
			URL:          fmt.Sprintf("%s/v%s/%s", nodeBaseURL, version, file),
			Checksum:     checksum,
			TopDirectory: true,
		}

		return artifact, artifact.Validate()
	}

	return Artifact{}, notAvailable(rt, system)
}

func resolveCaddy(rt Runtime, system platform.Info) (Artifact, error) {
	version, err := latestCaddy(rt.Version)
	if err != nil {
		return Artifact{}, fmt.Errorf("find caddy %s: %w", rt.Version, err)
	}
	rt.Version = version

	osName := system.OS
	if osName == "darwin" {
		osName = "mac"
	}

	release := fmt.Sprintf("%s/v%s", caddyBaseURL, version)
	file := fmt.Sprintf("caddy_%s_%s_%s%s", version, osName, system.Architecture, archiveExtension(system))

	checksums, err := readChecksums(fmt.Sprintf("%s/caddy_%s_checksums.txt", release, version))
	if err != nil {
		return Artifact{}, fmt.Errorf("find caddy %s: %w", version, err)
	}

	checksum, found := checksums[file]
	if !found {
		return Artifact{}, notAvailable(rt, system)
	}

	artifact := Artifact{
		Runtime:      rt,
		OS:           system.OS,
		Architecture: system.Architecture,
		URL:          release + "/" + file,
		Checksum:     checksum,
	}

	return artifact, artifact.Validate()
}

func latestCaddy(major string) (string, error) {
	response, err := get(fmt.Sprintf("%s/v%s/@latest", caddyVersionURL, major))
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	var latest struct{ Version string }
	if err := json.NewDecoder(response.Body).Decode(&latest); err != nil {
		return "", fmt.Errorf("read latest version: %w", err)
	}

	version, found := strings.CutPrefix(latest.Version, "v")
	if !found {
		return "", fmt.Errorf("unexpected version %q", latest.Version)
	}

	return version, nil
}

// readChecksums returns the checksum of each file. Each line looks like:
// <checksum>  <file>
func readChecksums(url string) (map[string]string, error) {
	response, err := get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	checksums := make(map[string]string)

	scanner := bufio.NewScanner(response.Body)
	for scanner.Scan() {
		if checksum, file, found := strings.Cut(scanner.Text(), "  "); found {
			checksums[file] = checksum
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read checksums: %w", err)
	}

	return checksums, nil
}

func archiveExtension(system platform.Info) string {
	if system.OS == "windows" {
		return ".zip"
	}

	return ".tar.gz"
}

func notAvailable(rt Runtime, system platform.Info) error {
	return fmt.Errorf("%s %s is not available for %s/%s", rt.Name, rt.Version, system.OS, system.Architecture)
}

func (a Artifact) Validate() error {
	switch {
	case a.Runtime.Name == "":
		return errors.New("runtime name is empty")
	case a.Runtime.Version == "":
		return errors.New("runtime version is empty")
	case a.OS == "":
		return errors.New("operating system is empty")
	case a.Architecture == "":
		return errors.New("architecture is empty")
	case a.URL == "":
		return errors.New("download URL is empty")
	}

	_, err := newHash(a.Checksum)

	return err
}
