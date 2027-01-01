package runtime

import (
	"github.com/thesvmm/Lunara/internal/platform"
)

// The "Downloads" folder of MySQL only keeps recent versions, this one keeps
// all of them.
const mysqlBaseURL = "https://cdn.mysql.com/archives/mysql-8.4"

type mysqlRelease struct {
	version, file, checksum string
}

// MySQL does not publish SHA-256 checksums, so there is no safe way to look up
// the newest version. These checksums are from files whose signature by MySQL
// was verified. Version 8.4.11 is the last one for Macs with an Intel
// processor.
var mysqlReleases = map[platform.Info]mysqlRelease{
	{OS: "darwin", Architecture: "amd64"}: {
		"8.4.11", "mysql-8.4.11-macos15-x86_64.tar.gz",
		"90e8aea10698d01b978f0179e72e8d5e2cbe9f9bd5771e88b0b75d7c82244d3f",
	},
	{OS: "darwin", Architecture: "arm64"}: {
		"8.4.13", "mysql-8.4.13-macos15-arm64.tar.gz",
		"f324f8950e24d4147470bbc6a6ef0b90ef93b91d3fc74154b3d2ba085b44912a",
	},
	{OS: "linux", Architecture: "amd64"}: {
		"8.4.13", "mysql-8.4.13-linux-glibc2.28-x86_64-minimal.tar.xz",
		"5dfbb764f731df40ef9e4f5d69aed32bdac8ba1af20bd96b7d40a942d83d4ed2",
	},
	{OS: "windows", Architecture: "amd64"}: {
		"8.4.13", "mysql-8.4.13-winx64.zip",
		"e9cd98b1d23f122987b1afca26ad942efec5891481103d48ae3cde237fa3ea54",
	},
}

func resolveMySQL(rt Runtime, system platform.Info) (Artifact, error) {
	release, found := mysqlReleases[system]
	if !found {
		return Artifact{}, notAvailable(rt, system)
	}
	rt.Version = release.version

	artifact := Artifact{
		Runtime:      rt,
		OS:           system.OS,
		Architecture: system.Architecture,
		Archives: []Archive{{
			URL:          mysqlBaseURL + "/" + release.file,
			Checksum:     release.checksum,
			TopDirectory: true,
		}},
	}

	return artifact, artifact.Validate()
}
