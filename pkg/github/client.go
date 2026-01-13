package github

import (
	"context"
	"fmt"
	"net/url"

	"github.com/google/go-github/v81/github"
)

// Client wraps the GitHub API client
type Client struct {
	*github.Client
}

// NewClient creates a new GitHub client
func NewClient(token string) *Client {
	var client *github.Client

	if token != "" {
		client = github.NewClient(nil).WithAuthToken(token)
	} else {
		client = github.NewClient(nil)
	}

	return &Client{Client: client}
}

// NewClientForApp creates a new GitHub client authenticated with a GitHub App
// It retrieves a fresh installation token for each invocation
func NewClientForApp(config AppConfig) (*Client, error) {
	// Get installation token
	token, err := GetAppInstallationToken(config)
	if err != nil {
		return nil, fmt.Errorf("failed to get app installation token: %w", err)
	}

	// Create authenticated client
	client := github.NewClient(nil).WithAuthToken(token)

	// Configure base URL if not github.com
	if config.APIBaseURL != "" && config.APIBaseURL != "https://api.github.com" {
		baseURL, err := url.Parse(config.APIBaseURL)
		if err != nil {
			return nil, fmt.Errorf("invalid API base URL: %w", err)
		}

		client, err = client.WithEnterpriseURLs(baseURL.String(), baseURL.String())
		if err != nil {
			return nil, fmt.Errorf("failed to set enterprise URLs: %w", err)
		}
	}

	return &Client{Client: client}, nil
}

// Example method to get a repository
func (c *Client) GetRepository(ctx context.Context, owner, repo string) (*github.Repository, error) {
	repository, _, err := c.Repositories.Get(ctx, owner, repo)
	return repository, err
}
