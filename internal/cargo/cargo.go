package cargo

import (
	"fmt"
	"os/exec"
)

// CargoExists checks if cargo exists
func CargoExists() bool {
	cmd := exec.Command(
		"cargo",
		"-v",
	)
	err := cmd.Run()
	if err != nil {
		return false
	}
	return true
}

// Build builds the rust project
func Build(
	tomlPath string,
	tags ...string,
) error {
	processedTags := []string{
		"build",
		"--manifest-path",
		tomlPath,
	}
	for _, tag := range tags {
		processedTags = append(
			processedTags,
			fmt.Sprintf(
				"--%s",
				tag,
			),
		)
	}
	cmd := exec.Command(
		"cargo",
		processedTags...,
	)
	err := cmd.Run()
	return err
}
