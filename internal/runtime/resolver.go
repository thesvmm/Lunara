package runtime

import (
	"fmt"

	"github.com/adtzslowy/Lunara/internal/platform"
)

type Artifact struct {
	Runtime      Runtime
	OS           string
	Architecture string
	URL          string
	Checksum     string
}

func Resolve(rt Runtime) (Artifact, error) {
	system := platform.Detect()

	return Artifact{
		Runtime:      rt,
		OS:           system.OS,
		Architecture: system.Architecture,
	}, nil
}

func (a Artifact) Validate() error {
	if a.Runtime.Name == "" {
		return fmt.Errorf("runtime name is empty")
	}

	if a.Runtime.Version == "" {
		return fmt.Errorf("runtime version is empty")
	}

	if a.OS == "" {
		return fmt.Errorf("operating system is empty")
	}

	if a.Architecture == "" {
		return fmt.Errorf("architecture is empty")
	}

	return nil
}
