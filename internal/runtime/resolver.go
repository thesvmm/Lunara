package runtime

import (
	"bufio"
	"errors"
	"fmt"
	"strings"

	"github.com/thesvmm/Lunara/internal/platform"
)

var nodeBaseURL = "https://nodejs.org/dist"

// Artifact is a downloadable archive. Runtime.Version holds the exact version.
type Artifact struct {
	Runtime      Runtime
	OS           string
	Architecture string
	URL          string
	Checksum     string // SHA-256, hex encoded
}

func Resolve(rt Runtime) (Artifact, error) {
	system := platform.Detect()

	switch rt.Name {
	case "node":
		return resolveNode(rt, system)
	default:
		return Artifact{}, fmt.Errorf("installing %s is not supported yet", rt.Name)
	}
}

func resolveNode(rt Runtime, system platform.Info) (Artifact, error) {
	osName, extension := system.OS, ".tar.gz"
	if system.OS == "windows" {
		osName, extension = "win", ".zip"
	}

	architecture := system.Architecture
	if architecture == "amd64" {
		architecture = "x64"
	}

	response, err := get(fmt.Sprintf("%s/latest-v%s.x/SHASUMS256.txt", nodeBaseURL, rt.Version))
	if err != nil {
		return Artifact{}, fmt.Errorf("find node %s: %w", rt.Version, err)
	}
	defer response.Body.Close()

	suffix := "-" + osName + "-" + architecture + extension

	scanner := bufio.NewScanner(response.Body)
	for scanner.Scan() {
		// Each line looks like: <sha256>  node-v22.24.0-linux-x64.tar.gz
		checksum, file, _ := strings.Cut(scanner.Text(), "  ")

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
		}

		return artifact, artifact.Validate()
	}

	if err := scanner.Err(); err != nil {
		return Artifact{}, fmt.Errorf("read node checksums: %w", err)
	}

	return Artifact{}, fmt.Errorf("node %s is not available for %s/%s", rt.Version, system.OS, system.Architecture)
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
	case len(a.Checksum) != 64:
		return fmt.Errorf("invalid SHA-256 checksum %q", a.Checksum)
	}

	return nil
}
