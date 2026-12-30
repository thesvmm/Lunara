package runtime

import (
	"fmt"

	"github.com/thesvmm/Lunara/internal/platform"
)

// php.net has no programs for macOS and Linux, so use those of StaticPHP.
var phpBaseURL = "https://dl.static-php.dev/v3/php-bin/common"

// phpPrograms has the command line program and PHP-FPM, which runs PHP for a
// web server.
type phpPrograms struct {
	CLI, FPM struct{ File, SHA256 string }
}

func resolvePHP(rt Runtime, system platform.Info) (Artifact, error) {
	var versions struct {
		Files map[string]string `json:"version-files"`
	}
	if err := getJSON(phpBaseURL+"/versions.json", &versions); err != nil {
		return Artifact{}, fmt.Errorf("find php %s: %w", rt.Version, err)
	}

	versionFile, found := versions.Files[rt.Version]
	if !found {
		return Artifact{}, notAvailable(rt, system)
	}

	var release struct {
		Version   string `json:"php-version"`
		Artifacts map[string]phpPrograms
	}
	if err := getJSON(phpBaseURL+"/"+versionFile, &release); err != nil {
		return Artifact{}, fmt.Errorf("find php %s: %w", rt.Version, err)
	}

	osName := system.OS
	if osName == "darwin" {
		osName = "macos"
	}

	architecture := system.Architecture
	switch architecture {
	case "amd64":
		architecture = "x86_64"
	case "arm64":
		architecture = "aarch64"
	}

	target := osName + "-" + architecture
	programs, found := release.Artifacts[target]
	if !found && target == "macos-x86_64" && rt.Version == "8.4" {
		release.Version, programs = lastIntelMac()
	}
	rt.Version = release.Version

	if programs.CLI.File == "" || programs.FPM.File == "" {
		return Artifact{}, notAvailable(rt, system)
	}

	artifact := Artifact{
		Runtime:      rt,
		OS:           system.OS,
		Architecture: system.Architecture,
		Archives: []Archive{
			{URL: phpBaseURL + "/" + programs.CLI.File, Checksum: programs.CLI.SHA256},
			{URL: phpBaseURL + "/" + programs.FPM.File, Checksum: programs.FPM.SHA256},
		},
	}

	return artifact, artifact.Validate()
}

// lastIntelMac returns the last PHP 8.4 that StaticPHP published for Macs with
// an Intel processor. It is only used while there is no newer one.
func lastIntelMac() (version string, programs phpPrograms) {
	programs.CLI.File = "php-8.4.27-1-cli-macos-x86_64.tar.gz"
	programs.CLI.SHA256 = "657424a75b9d147919a8d5fbcdd230d7cd8361da0cc3794e3bde3cd8d36abaaa"
	programs.FPM.File = "php-8.4.27-1-fpm-macos-x86_64.tar.gz"
	programs.FPM.SHA256 = "3561d5652feea0d8934acc92529d43283e80a73f207a9f857af76d38b584df45"

	return "8.4.27", programs
}
