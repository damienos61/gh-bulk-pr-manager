package api

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/google/go-github/v50/github"
	"github.com/username/gh-bulk-pr-manager/pkg/types"
	"golang.org/x/oauth2"
	"golang.org/x/sync/errgroup"
)

type Client struct {
	client *github.Client
	repo   string
	owner  string
	name   string
}

// NewClient initializes the GitHub client with Context and Token support
func NewClient(ctx context.Context, token, repo string) (*Client, error) {
	if token == "" {
		token = getTokenFromEnv()
	}

	if token == "" {
		return nil, fmt.Errorf("GitHub token is missing. Set GITHUB_TOKEN or use --token")
	}

	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid repo format: %s, expected owner/name", repo)
	}

	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	// Support for Mock API via environment variable
	if apiURL := os.Getenv("GITHUB_API_URL"); apiURL != "" {
		baseURL, err := url.Parse(apiURL)
		if err == nil {
			client.BaseURL = baseURL
		}
	}

	return &Client{
		client: client,
		repo:   repo,
		owner:  parts[0],
		name:   parts[1],
	}, nil
}

// GetPR fetches a single PR by its number (Required for view.go)
func (c *Client) GetPR(ctx context.Context, numberStr string) (*types.PullRequest, error) {
	num, err := strconv.Atoi(numberStr)
	if err != nil {
		return nil, fmt.Errorf("invalid PR number: %s", numberStr)
	}

	ghPR, _, err := c.client.PullRequests.Get(ctx, c.owner, c.name, num)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch PR #%d: %w", num, err)
	}

	return c.mapToInternal(ghPR), nil
}

// ListPRs fetches PRs and handles pagination
func (c *Client) ListPRs(ctx context.Context, filters []types.Filter) ([]types.PullRequest, error) {
	opts := &github.PullRequestListOptions{
		State:       "open",
		ListOptions: github.ListOptions{PerPage: 100},
	}

	for _, f := range filters {
		switch strings.ToLower(f.Key) {
		case "state":
			opts.State = f.Value
		case "base":
			opts.Base = f.Value
		case "head":
			opts.Head = f.Value
		}
	}

	var allPRs []*github.PullRequest
	for {
		prs, resp, err := c.client.PullRequests.List(ctx, c.owner, c.name, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to list PRs: %w", err)
		}
		allPRs = append(allPRs, prs...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return c.convertToInternal(allPRs), nil
}

// MergePR executes the merge operation
func (c *Client) MergePR(ctx context.Context, number int, config types.MergeConfig) error {
	opts := &github.PullRequestOptions{
		MergeMethod: config.Strategy,
	}

	if config.CommitTitle != "" {
		opts.CommitTitle = config.CommitTitle
	}

	_, _, err := c.client.PullRequests.Merge(ctx, c.owner, c.name, number, config.Message, opts)
	return err
}

// UpdateLabels manages PR labels
func (c *Client) UpdateLabels(ctx context.Context, number int, config types.LabelConfig) error {
	if len(config.Set) > 0 {
		_, _, err := c.client.Issues.ReplaceLabelsForIssue(ctx, c.owner, c.name, number, config.Set)
		return err
	}

	current, _, err := c.client.Issues.ListLabelsByIssue(ctx, c.owner, c.name, number, nil)
	if err != nil {
		return err
	}

	labelMap := make(map[string]bool)
	for _, l := range current {
		labelMap[l.GetName()] = true
	}

	for _, l := range config.Remove {
		delete(labelMap, l)
	}
	for _, l := range config.Add {
		labelMap[l] = true
	}

	var newList []string
	for l := range labelMap {
		newList = append(newList, l)
	}

	_, _, err = c.client.Issues.ReplaceLabelsForIssue(ctx, c.owner, c.name, number, newList)
	return err
}

// AssignPR manages assignees and reviewers
func (c *Client) AssignPR(ctx context.Context, number int, config types.AssignConfig) error {
	if config.ClearFirst {
		_, _, err := c.client.Issues.Edit(ctx, c.owner, c.name, number, &github.IssueRequest{
			Assignees: &[]string{},
		})
		if err != nil {
			return err
		}
	}

	if len(config.Assignees) > 0 {
		_, _, err := c.client.Issues.AddAssignees(ctx, c.owner, c.name, number, config.Assignees)
		if err != nil {
			return err
		}
	}

	if len(config.Reviewers) > 0 {
		reviewReq := github.ReviewersRequest{Reviewers: config.Reviewers}
		_, _, err := c.client.PullRequests.RequestReviewers(ctx, c.owner, c.name, number, reviewReq)
		return err
	}

	return nil
}

// ClosePR closes a PR
func (c *Client) ClosePR(ctx context.Context, number int, comment string) error {
	if comment != "" {
		_, _, _ = c.client.Issues.CreateComment(ctx, c.owner, c.name, number, &github.IssueComment{Body: github.String(comment)})
	}

	_, _, err := c.client.Issues.Edit(ctx, c.owner, c.name, number, &github.IssueRequest{
		State: github.String("closed"),
	})
	return err
}

// ProcessBatch executes functions concurrently
func (c *Client) ProcessBatch(ctx context.Context, prs []types.PullRequest, fn func(types.PullRequest) error) []types.Result {
	results := make([]types.Result, len(prs))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(10)

	for i, pr := range prs {
		i, pr := i, pr
		g.Go(func() error {
			err := fn(pr)
			results[i] = types.Result{
				PRNumber: pr.Number,
				Success:  err == nil,
				Error:    err,
			}
			return nil
		})
	}

	_ = g.Wait()
	return results
}

// mapToInternal converts a single GitHub PR to internal struct
func (c *Client) mapToInternal(p *github.PullRequest) *types.PullRequest {
	var labels []types.Label
	for _, l := range p.Labels {
		labels = append(labels, types.Label{
			Name: l.GetName(),
		})
	}

	return &types.PullRequest{
		Number:    p.GetNumber(),
		Title:     p.GetTitle(),
		Author:    p.GetUser().GetLogin(),
		Labels:    labels,
		State:     p.GetState(),
		Draft:     p.GetDraft(),
		Body:      p.GetBody(),
		HTMLURL:   p.GetHTMLURL(),
		CreatedAt: p.GetCreatedAt().Time,
		UpdatedAt: p.GetUpdatedAt().Time,
		Merged:    p.GetMerged(),
		BaseRef:   p.GetBase().GetRef(),
		HeadRef:   p.GetHead().GetRef(),
	}
}

func (c *Client) convertToInternal(ghPRs []*github.PullRequest) []types.PullRequest {
	res := make([]types.PullRequest, 0, len(ghPRs))
	for _, p := range ghPRs {
		res = append(res, *c.mapToInternal(p))
	}
	return res
}

func getTokenFromEnv() string {
	for _, env := range []string{"GITHUB_TOKEN", "GH_TOKEN"} {
		if v := os.Getenv(env); v != "" {
			return v
		}
	}
	return ""
}
