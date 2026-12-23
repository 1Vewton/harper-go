package sys

import (
	"fmt"
)

// GetLibName gets the name for library
func GetLibName(
	middleLayerName string,
	version string,
	suffix string,
) string {
	sysName := GetSystemInfo()
	return fmt.Sprintf(
		"%s_%s_%s.%s",
		middleLayerName,
		sysName,
		version,
		suffix,
	)
}
