package aiproj

import (
	"github.com/POSIdev-community/aiproj/versions"

	"github.com/POSIdev-community/aictl/internal/core/domain/version"
)

var (
	targetV19, _  = version.NewVersion(versions.V1_9)
	targetV110, _ = version.NewVersion(versions.V1_10)
	targetV111, _ = version.NewVersion(versions.V1_11)
	targetV112, _ = version.NewVersion(versions.V1_12)
	targetV113, _ = version.NewVersion(versions.V1_13)

	serverV60, _ = version.NewVersion("6.0.0")
	serverV61, _ = version.NewVersion("6.1.0")
	serverV64, _ = version.NewVersion("6.4.0")
	serverV65, _ = version.NewVersion("6.5.0")
)

func getTargetVersion(serverVersion version.Version) string {
	switch {
	case !serverVersion.Less(serverV65):
		return targetV113.String()
	case !serverVersion.Less(serverV64):
		return targetV112.String()
	case !serverVersion.Less(serverV61):
		return targetV111.String()
	case !serverVersion.Less(serverV60):
		return targetV110.String()
	default:
		return targetV19.String()
	}
}
