package main

import (
	"fmt"

	"github.com/1Vewton/harper-go/cmd/setup/auth"
)

const currentVersion string = "v0.1.0"
const ownerName string = "1Vewton"
const repoName string = "harper-go"

func main() {
	fmt.Println(
		"Start setting up harper-go...",
	)
	fmt.Println(
		"Start validating current version",
	)
	auth.GetToken()
}
