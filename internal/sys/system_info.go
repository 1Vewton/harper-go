package sys

import (
	"fmt"
	"runtime"
)

// GetSystemInfo gets the info for the system
func GetSystemInfo() string {
	return fmt.Sprintf(
		"%s-%s",
		runtime.GOOS,
		runtime.GOARCH,
	)
}
