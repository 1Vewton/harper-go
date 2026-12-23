package auth

import (
	"testing"
)

// TestChecksum tests the checksum for files
func TestChecksum(t *testing.T) {
	t.Parallel()
	const testDataPath string = "./testdata/test.txt"
	sha1, err := GetSHA256(testDataPath)
	if err != nil {
		t.Fatal(err)
	}
	sha2, err := GetSHA256(testDataPath)
	if err != nil {
		t.Fatal(err)
	}
	if sha1 != sha2 {
		t.Fatalf(
			"expected the sha256 values to be the same, got %s and %s",
			sha1,
			sha2,
		)
	}
}

// TestGithubChecksum checks the checksum by managing github checksum
func TestGithubChecksum(t *testing.T) {
	t.Parallel()
	const originalCode string = "sha256:f677b23c0ef5675b4bd389d6acf8f18fb7d8b5e405036565b1e71ffc0bd8aad0"
	const filePath string = "testdata/phontx_0.1.0_checksums.txt"
	validated, err := ValidateChecksumByGithub(
		originalCode,
		filePath,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !validated {
		t.Fatalf(
			"expected the file to get successfully validated: %s",
			filePath,
		)
	}
}
