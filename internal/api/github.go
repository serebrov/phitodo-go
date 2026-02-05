package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/sebherzinger/phitodo-tui/internal/domain"
)

const githubAPIBase = "https://api.github.com"

// GitHubClient handles GitHub API requests
type GitHubClient struct {
	token      string
	httpClient *http.Client
}

// NewGitHubClient creates a new GitHub API client
func NewGitHubClient(token string) *GitHubClient {
	return &GitHubClient{
		token: token,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// SetToken updates the API token
func (c *GitHubClient) SetToken(token string) {
	c.token = token
}

// githubIssueResponse represents the API response structure
type githubIssueResponse struct {
	ID            int    `json:"id"`
	Number        int    `json:"number"`
	Title         string `json:"title"`
	HTMLURL       string `json:"html_url"`
	State         string `json:"state"`
	RepositoryURL string `json:"repository_url,omitempty"`
	Repository    *struct {
		FullName string `json:"full_name"`
	} `json:"repository,omitempty"`
	User *struct {
		Login string `json:"login"`
	} `json:"user,omitempty"`
	PullRequest interface{} `json:"pull_request,omitempty"`
}

// githubSearchResponse represents search API response
type githubSearchResponse struct {
	Items []githubIssueResponse `json:"items"`
}

// FetchAssignedIssues returns issues assigned to the authenticated user
func (c *GitHubClient) FetchAssignedIssues(ctx context.Context) ([]domain.GitHubIssue, error) {
	if c.token == "" {
		return nil, fmt.Errorf("GitHub token not configured")
	}

	url := githubAPIBase + "/issues?filter=assigned&state=open&per_page=100"
	resp, err := c.doRequest(ctx, url)
	if err != nil {
		return nil, err
	}

	var items []githubIssueResponse
	if err := json.Unmarshal(resp, &items); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Filter out pull requests
	var issues []domain.GitHubIssue
	for _, item := range items {
		if item.PullRequest != nil {
			continue // Skip PRs
		}
		issues = append(issues, normalizeIssue(item))
	}

	return issues, nil
}

// FetchReviewRequestedPRs returns PRs where user is requested to review
func (c *GitHubClient) FetchReviewRequestedPRs(ctx context.Context) ([]domain.GitHubIssue, error) {
	if c.token == "" {
		return nil, fmt.Errorf("GitHub token not configured")
	}

	url := githubAPIBase + "/search/issues?q=review-requested:@me+is:open+is:pr&per_page=100"
	resp, err := c.doRequest(ctx, url)
	if err != nil {
		return nil, err
	}

	var searchResp githubSearchResponse
	if err := json.Unmarshal(resp, &searchResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	var prs []domain.GitHubIssue
	for _, item := range searchResp.Items {
		issue := normalizeIssue(item)
		issue.IsPR = true
		prs = append(prs, issue)
	}

	return prs, nil
}

// FetchMyOpenPRs returns open PRs authored by the user
func (c *GitHubClient) FetchMyOpenPRs(ctx context.Context) ([]domain.GitHubIssue, error) {
	if c.token == "" {
		return nil, fmt.Errorf("GitHub token not configured")
	}

	url := githubAPIBase + "/search/issues?q=author:@me+is:open+is:pr&per_page=100"
	resp, err := c.doRequest(ctx, url)
	if err != nil {
		return nil, err
	}

	var searchResp githubSearchResponse
	if err := json.Unmarshal(resp, &searchResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	var prs []domain.GitHubIssue
	for _, item := range searchResp.Items {
		issue := normalizeIssue(item)
		issue.IsPR = true
		prs = append(prs, issue)
	}

	return prs, nil
}

func (c *GitHubClient) doRequest(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "token "+c.token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("invalid GitHub token")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub API error: %d", resp.StatusCode)
	}

	var body []byte
	body = make([]byte, 0, 1024*1024)
	buf := make([]byte, 1024)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			body = append(body, buf[:n]...)
		}
		if err != nil {
			break
		}
	}

	return body, nil
}

func normalizeIssue(item githubIssueResponse) domain.GitHubIssue {
	issue := domain.GitHubIssue{
		ID:      item.ID,
		Number:  item.Number,
		Title:   item.Title,
		HTMLURL: item.HTMLURL,
		State:   item.State,
		IsPR:    item.PullRequest != nil,
	}

	if item.User != nil {
		issue.UserLogin = item.User.Login
	}

	// Get repo full name from repository or parse from URLs
	if item.Repository != nil && item.Repository.FullName != "" {
		issue.RepoFullName = item.Repository.FullName
	} else if item.RepositoryURL != "" {
		issue.RepoFullName = fullNameFromRepositoryURL(item.RepositoryURL)
	} else if item.HTMLURL != "" {
		issue.RepoFullName = fullNameFromHTMLURL(item.HTMLURL)
	}

	return issue
}

// fullNameFromRepositoryURL parses "https://api.github.com/repos/owner/repo"
func fullNameFromRepositoryURL(url string) string {
	const prefix = "https://api.github.com/repos/"
	if strings.HasPrefix(url, prefix) {
		return strings.TrimPrefix(url, prefix)
	}
	return ""
}

// fullNameFromHTMLURL parses "https://github.com/owner/repo/..."
func fullNameFromHTMLURL(url string) string {
	const prefix = "https://github.com/"
	if strings.HasPrefix(url, prefix) {
		path := strings.TrimPrefix(url, prefix)
		parts := strings.Split(path, "/")
		if len(parts) >= 2 {
			return parts[0] + "/" + parts[1]
		}
	}
	return ""
}
