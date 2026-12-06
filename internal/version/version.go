package version

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/v1kt0r-ux/pr0tun/internal/format"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
)

const githubRepositoryAPIURL = "https://api.github.com/repos/v1kt0r-ux/pr0tun"

// GetMessage returns a message for the user describing if there is a newer version
// available. It should only be called once the tunnel is established.
func GetMessage(ctx context.Context, buildInfo models.BuildInformation,
	client *http.Client,
) (message string, err error) {
	if buildInfo.Version == "latest" {
		// Find # of commits between current commit and latest commit
		commitsSince, found, err := getCommitsSince(ctx, client, buildInfo.Commit)
		switch {
		case err != nil:
			return "", fmt.Errorf("getting commits: %w", err)
		case !found:
			return fmt.Sprintf("Commit %s is not in the recent history of the default branch, "+
				"it may be from a pull request, a fork or be very old", buildInfo.Commit), nil
		case commitsSince == 0:
			return fmt.Sprintf("You are running on the bleeding edge of %s!", buildInfo.Version), nil
		}
		commits := "commits"
		if commitsSince == 1 {
			commits = "commit"
		}
		return fmt.Sprintf("You are running %d %s behind the most recent %s", commitsSince, commits, buildInfo.Version), nil
	}
	tagName, name, releaseTime, found, err := getLatestRelease(ctx, client)
	switch {
	case err != nil:
		return "", fmt.Errorf("getting latest release: %w", err)
	case !found:
		return fmt.Sprintf("You are running version %s and no release is published yet", buildInfo.Version), nil
	case tagName == buildInfo.Version:
		return fmt.Sprintf("You are running the latest release %s", buildInfo.Version), nil
	}
	timeSinceRelease := format.FriendlyDuration(time.Since(releaseTime))
	return fmt.Sprintf("There is a new release %s (%s) created %s ago",
			tagName, name, timeSinceRelease),
		nil
}

func getLatestRelease(ctx context.Context, client *http.Client) (
	tagName, name string, publishedAt time.Time, found bool, err error,
) {
	var releases []githubRelease
	const url = githubRepositoryAPIURL + "/releases"
	err = getJSON(ctx, client, url, &releases)
	if err != nil {
		return "", "", publishedAt, false, err
	}
	// Sort releases by tag names (semver)
	sort.Slice(releases, func(i, j int) bool {
		return releases[i].TagName > releases[j].TagName
	})
	for _, release := range releases {
		if release.Prerelease {
			continue
		}
		return release.TagName, release.Name, release.PublishedAt, true, nil
	}
	return "", "", publishedAt, false, nil
}

func getCommitsSince(ctx context.Context, client *http.Client, commitShort string) (
	n int, found bool, err error,
) {
	const url = githubRepositoryAPIURL + "/commits?per_page=100"
	var commits []githubCommit
	err = getJSON(ctx, client, url, &commits)
	if err != nil {
		return 0, false, err
	}
	for i := range commits {
		if len(commits[i].Sha) >= len(commitShort) && commits[i].Sha[:len(commitShort)] == commitShort {
			return n, true, nil
		}
		n++
	}
	return 0, false, nil
}
