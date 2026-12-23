package auth

import (
	"fmt"
	"strings"

	"github.com/codingsince1985/checksum"
)

const (
	// Sha256 defines the sha256 method
	Sha256 string = "sha256"
)

// GetSHA256 gets the checksum for SHA256
func GetSHA256(
	filePath string,
) (string, error) {
	return checksum.SHA256sum(
		filePath,
	)
}

// GhChecksum gets the checksum according to github checksum code.
// returns the method of checksum and the code.
func GhChecksum(
	originalCode string,
) (string, string, error) {
	separated := strings.Split(
		originalCode,
		":",
	)
	if len(separated) != 2 {
		return "", "", fmt.Errorf(
			"the length of the separated string is %d instead of %d for code %s",
			len(separated),
			2,
			originalCode,
		)
	}
	return separated[0], separated[1], nil
}

// ValidateChecksumByGithub validates the checksum by provided by github
func ValidateChecksumByGithub(
	originalCode string,
	filePath string,
) (bool, error) {
	method, code, err := GhChecksum(
		originalCode,
	)
	if err != nil {
		return false, err
	}
	switch method {
	case Sha256:
		sha256Code, err := GetSHA256(
			filePath,
		)
		if err != nil {
			return false, err
		}
		if sha256Code != code {
			return false, nil
		}
		return true, nil
	default:
		return false, fmt.Errorf(
			"method %s does not supported",
			method,
		)
	}
}
