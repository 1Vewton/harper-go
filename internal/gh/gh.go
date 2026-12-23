package gh

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/google/go-github/v93/github"
)

// Requester defines the basic requester
type Requester struct {
	client *github.Client
}

// NewRequester creates new requester
func NewRequester(
	token *string,
) (*Requester, error) {
	opts := []github.ClientOptionsFunc{}
	if token != nil {
		opts = append(
			opts,
			github.WithAuthToken(
				*token,
			),
		)
	}
	client, err := github.NewClient(
		opts...,
	)
	if err != nil {
		return nil, err
	}
	return &Requester{
		client: client,
	}, nil
}

// HasRelease checks if there is release for the repo
func (requester *Requester) HasRelease(
	ctx context.Context,
	owner string,
	repo string,
	releaseTag string,
) (bool, error) {
	releases, _, err := requester.client.Repositories.ListReleases(
		ctx,
		owner,
		repo,
		&github.ListOptions{},
	)
	if err != nil {
		return false, err
	}
	for _, release := range releases {
		if release.TagName == releaseTag {
			return true, nil
		}
	}
	return false, nil
}

// DownloadRelease downloads the release
func (requester *Requester) DownloadRelease(
	ctx context.Context,
	redirectClient *http.Client,
	owner string,
	repo string,
	releaseTag string,
	assetName string,
) ([]byte, *string, error) {
	hasRelease, err := requester.HasRelease(
		ctx,
		owner,
		repo,
		releaseTag,
	)
	if err != nil {
		return nil, nil, err
	}
	if !hasRelease {
		return nil, nil, fmt.Errorf(
			"for repo %s/%s, no tag %s exists for releases",
			owner,
			repo,
			releaseTag,
		)
	}
	releaseFetched, _, err := requester.client.Repositories.GetReleaseByTag(
		ctx,
		owner,
		repo,
		releaseTag,
	)
	if err != nil {
		return nil, nil, err
	}
	assets, _, err := requester.client.Repositories.ListReleaseAssets(
		ctx,
		owner,
		repo,
		releaseFetched.GetID(),
		&github.ListOptions{},
	)
	if err != nil {
		return nil, nil, err
	}
	for _, asset := range assets {
		currentAssetName := asset.GetName()
		if currentAssetName == assetName {
			closer, _, err := requester.client.Repositories.DownloadReleaseAsset(
				ctx,
				owner,
				repo,
				asset.GetID(),
				redirectClient,
			)
			if err != nil {
				return nil, nil, err
			}
			directClose := func() {
				_ = closer.Close()
			}
			defer directClose()
			byteData := []byte{}
			buffer := bytes.NewBuffer(
				byteData,
			)
			var byteWriter io.Writer = buffer
			_, err = io.Copy(
				byteWriter,
				closer,
			)
			if err != nil {
				return nil, nil, err
			}
			checksum := asset.GetDigest()
			return buffer.Bytes(), &checksum, nil
		}
	}
	return nil, nil, fmt.Errorf(
		"cannot find release with name %s",
		assetName,
	)
}

// AddAsset adds asset built to the release
func (requester *Requester) AddAsset(
	ctx context.Context,
	assetData []byte,
	assetName string,
	label string,
	owner string,
	repo string,
	releaseTag string,
) error {
	dataReader := bytes.NewReader(
		assetData,
	)
	hasRelease, err := requester.HasRelease(
		ctx,
		owner,
		repo,
		releaseTag,
	)
	if err != nil {
		return err
	}
	if !hasRelease {
		return fmt.Errorf(
			"no such release tag %s for repo %s/%s",
			releaseTag,
			owner,
			repo,
		)
	}
	releaseFetched, _, err := requester.client.Repositories.GetReleaseByTag(
		ctx,
		owner,
		repo,
		releaseTag,
	)
	if err != nil {
		return err
	}
	opts := &github.UploadOptions{
		Name:  assetName,
		Label: label,
	}
	_, _, err = requester.client.Repositories.UploadReleaseAssetFromRelease(
		ctx,
		releaseFetched,
		opts,
		dataReader,
		int64(len(assetData)),
	)
	return err
}
