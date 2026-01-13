package github

import (
	"context"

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

// Example method to get a repository
func (c *Client) GetRepository(ctx context.Context, owner, repo string) (*github.Repository, error) {
	repository, _, err := c.Repositories.Get(ctx, owner, repo)
	return repository, err
}
