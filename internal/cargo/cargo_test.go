package cargo

import (
	"testing"
)

// TestCargoExists test whether cargo exists
func TestCargoExists(t *testing.T) {
	t.Parallel()
	cargoExists := CargoExists()
	if !cargoExists {
		t.Fatal(
			"this device should have cargo",
		)
	}
}
