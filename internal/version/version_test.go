package version

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
)

type roundTripFunc func(request *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func Test_GetMessage(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		buildInfo    models.BuildInformation
		expectedURL  string
		responseBody string
		message      string
	}{
		"latest_on_bleeding_edge": {
			buildInfo:    models.BuildInformation{Version: "latest", Commit: "91bb2da"},
			expectedURL:  "https://api.github.com/repos/v1kt0r-ux/pr0tun/commits?per_page=100",
			responseBody: `[{"sha":"91bb2da0000000000000000000000000000000000"}]`,
			message:      "You are running on the bleeding edge of latest!",
		},
		"latest_one_commit_behind": {
			buildInfo:   models.BuildInformation{Version: "latest", Commit: "91bb2da"},
			expectedURL: "https://api.github.com/repos/v1kt0r-ux/pr0tun/commits?per_page=100",
			responseBody: `[{"sha":"44403ca0000000000000000000000000000000000"},` +
				`{"sha":"91bb2da0000000000000000000000000000000000"}]`,
			message: "You are running 1 commit behind the most recent latest",
		},
		"latest_commit_not_found": {
			buildInfo:    models.BuildInformation{Version: "latest", Commit: "91bb2da"},
			expectedURL:  "https://api.github.com/repos/v1kt0r-ux/pr0tun/commits?per_page=100",
			responseBody: `[{"sha":"44403ca0000000000000000000000000000000000"}]`,
			message: "Commit 91bb2da is not in the recent history of the default branch, " +
				"it may be from a pull request, a fork or be very old",
		},
		"no_release_published": {
			buildInfo:    models.BuildInformation{Version: "pr-7", Commit: "91bb2da"},
			expectedURL:  "https://api.github.com/repos/v1kt0r-ux/pr0tun/releases",
			responseBody: `[]`,
			message:      "You are running version pr-7 and no release is published yet",
		},
		"latest_release": {
			buildInfo:    models.BuildInformation{Version: "v1.0.0", Commit: "91bb2da"},
			expectedURL:  "https://api.github.com/repos/v1kt0r-ux/pr0tun/releases",
			responseBody: `[{"tag_name":"v1.0.0","name":"v1.0.0","published_at":"2026-12-01T00:00:00Z"}]`,
			message:      "You are running the latest release v1.0.0",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client := &http.Client{
				Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
					assert.Equal(t, testCase.expectedURL, request.URL.String())
					return &http.Response{
						StatusCode: http.StatusOK,
						Status:     http.StatusText(http.StatusOK),
						Body:       io.NopCloser(strings.NewReader(testCase.responseBody)),
					}, nil
				}),
			}

			message, err := GetMessage(t.Context(), testCase.buildInfo, client)

			require.NoError(t, err)
			assert.Equal(t, testCase.message, message)
		})
	}
}
