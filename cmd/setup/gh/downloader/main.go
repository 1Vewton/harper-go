package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/1Vewton/harper-go/cmd/setup/auth"
	"github.com/1Vewton/harper-go/cmd/setup/gh"
)

func main() {
	ctx := context.Background()
	// New github client
	token, exists := auth.GetToken()
	var tokenPass *string
	if !exists {
		tokenPass = nil
	} else {
		tokenPass = &token
	}
	githubClient, err := gh.NewRequester(
		tokenPass,
	)
	if err != nil {
		panic(err)
	}
	// Start the program
	fmt.Println(
		"start to download asset from releases: ",
	)
	var owner string
	fmt.Println(
		"Input the owner of the repo: ",
	)
	_, err = fmt.Scan(&owner)
	if err != nil {
		panic(err)
	}
	var repoName string
	fmt.Println(
		"Input the name of the repo: ",
	)
	_, err = fmt.Scan(&repoName)
	if err != nil {
		panic(err)
	}
	var releaseTagName string
	fmt.Println(
		"Input the name of the release tag: ",
	)
	_, err = fmt.Scan(&releaseTagName)
	if err != nil {
		panic(err)
	}
	var assetName string
	fmt.Println(
		"Input the name of the asset: ",
	)
	_, err = fmt.Scan(&assetName)
	if err != nil {
		panic(err)
	}
	// Start downloading
	redirectClient := &http.Client{
		Timeout: 5 * time.Second,
	}
	byteData, checksum, err := githubClient.DownloadRelease(
		ctx,
		redirectClient,
		owner,
		repoName,
		releaseTagName,
		assetName,
	)
	if checksum == nil {
		panic(
			"failed to get checksum",
		)
	}
	if err != nil {
		panic(err)
	}
	filePath := fmt.Sprintf(
		"./%s",
		assetName,
	)
	err = os.WriteFile(
		filePath,
		byteData,
		0644,
	)
	if err != nil {
		panic(err)
	}
	isValidated, err := auth.ValidateChecksumByGithub(
		*checksum,
		filePath,
	)
	if err != nil {
		panic(err)
	}
	if !isValidated {
		panic("The downloaded data is not successfully validated")
	}
}
