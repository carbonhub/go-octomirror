package github

import (
	"context"
	"fmt"

	gogithub "github.com/google/go-github/v81/github"
)

// ListAppInstallableOrganizations lists all organizations that the GitHub App installation
// has access to in the specified enterprise.
// It automatically handles pagination to retrieve all organizations.
func (c *Client) ListAppInstallableOrganizations(ctx context.Context, enterpriseName string) ([]string, error) {
	var allOrgs []string

	opts := &gogithub.ListOptions{
		Page:    1,
		PerPage: 100,
	}

	for {
		orgs, resp, err := c.Enterprise.ListAppInstallableOrganizations(ctx, enterpriseName, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list organizations: %w", err)
		}

		for _, org := range orgs {
			allOrgs = append(allOrgs, org.Login)
		}

		// Check if there are more pages
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allOrgs, nil
}
