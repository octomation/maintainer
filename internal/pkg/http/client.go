package http

import (
	"context"
	"net/http"

	"github.com/google/go-github/v94/github"
	"golang.org/x/oauth2"
)

// GitHubClient keeps the caller's transport and timeout. Let go-github
// scope credentials to GitHub origins, including on redirects.
func GitHubClient(ctx context.Context, token string, wrap func(http.RoundTripper) http.RoundTripper) *github.Client {
	base := oauth2.NewClient(ctx, nil)
	transport := base.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	if wrap != nil {
		transport = wrap(transport)
	}
	opts := []github.ClientOptionsFunc{github.WithTransport(transport)}
	if base.Timeout > 0 {
		opts = append(opts, github.WithTimeout(base.Timeout))
	}
	if token != "" {
		opts = append(opts, github.WithAuthToken(token))
	}
	client, err := github.NewClient(opts...)
	if err != nil {
		panic(err) // All options are validated above.
	}
	return client
}
