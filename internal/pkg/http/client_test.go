package http_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	xhttp "go.octolab.org/toolset/maintainer/internal/pkg/http"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGitHubClient(t *testing.T) {
	for _, token := range []string{"", "test-token"} {
		var headers []string
		base := &http.Client{Timeout: time.Second, Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			headers = append(headers, r.Header.Get("Authorization"))
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}")), Request: r}, nil
		})}
		ctx := context.WithValue(t.Context(), oauth2.HTTPClient, base)
		client := xhttp.GitHubClient(ctx, token, nil)
		require.Equal(t, base.Timeout, client.Client().Timeout)
		_, _, err := client.Users.Get(ctx, "")
		require.NoError(t, err)
		for _, url := range []string{"https://api.github.com/graphql", "https://example.org/"} {
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
			require.NoError(t, err)
			resp, err := client.Client().Do(req)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
		}
		auth := ""
		if token != "" {
			auth = "Bearer " + token
		}
		require.Equal(t, []string{auth, auth, ""}, headers)
	}
}
