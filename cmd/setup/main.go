package main

import (
	"context"
	"fmt"

	"github.com/1Vewton/harper-go/cmd/setup/auth"
	"github.com/1Vewton/harper-go/cmd/setup/gh"
)

const currentVersion string = "v0.1.0"
const ownerName string = "1Vewton"
const repoName string = "harper-go"

func main() {
	ctx := context.Background()
	fmt.Println(
		"Start setting up harper-go...",
	)
	fmt.Println(
		"Start validating current version",
	)
	tokenFetched, exists := auth.GetToken()
	var token *string
	if exists {
		token = &tokenFetched
	} else {
		token = nil
	}
	requester, err := gh.NewRequester(
		token,
	)
	if err != nil {
		panic(err)
	}
	hasRelease, err := requester.HasRelease(
		ctx,
		ownerName,
		repoName,
		currentVersion,
	)
	if err != nil {
		panic(err)
	}
	if !hasRelease {
		panic(
			fmt.Sprintf(
				"%s/%s does not have release tag %s",
				ownerName,
				repoName,
				currentVersion,
			),
		)
	}
}
