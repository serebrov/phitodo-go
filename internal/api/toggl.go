package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sebherzinger/phitodo-tui/internal/domain"
)

const togglAPIBase = "https://api.track.toggl.com/api/v9"

// TogglClient handles Toggl API requests
type TogglClient struct {
	token      string
	httpClient *http.Client
}

// NewTogglClient creates a new Toggl API client
func NewTogglClient(token string) *TogglClient {
	return &TogglClient{
		token: token,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// SetToken updates the API token
func (c *TogglClient) SetToken(token string) {
	c.token = token
}

// togglTimeEntryResponse represents the API response structure
type togglTimeEntryResponse struct {
	ID          int     `json:"id"`
	Description *string `json:"description"`
	Duration    int     `json:"duration"`
	Start       string  `json:"start"`
	Stop        *string `json:"stop"`
	ProjectID   *int    `json:"project_id"`
	PID         *int    `json:"pid"` // Alternative field name
	ProjectName *string `json:"project_name"`
}

// togglProjectResponse represents a project in the API response
type togglProjectResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// FetchTimeEntries returns time entries for a date range
func (c *TogglClient) FetchTimeEntries(ctx context.Context, startDate, endDate string) ([]domain.TogglTimeEntry, error) {
	if c.token == "" {
		return nil, fmt.Errorf("Toggl token not configured")
	}

	url := fmt.Sprintf("%s/me/time_entries?start_date=%s&end_date=%s&meta=true",
		togglAPIBase, startDate, endDate)

	resp, err := c.doRequest(ctx, url)
	if err != nil {
		return nil, err
	}

	// Handle both array and {items: []} response formats
	var items []togglTimeEntryResponse
	if err := json.Unmarshal(resp, &items); err != nil {
		// Try parsing as {items: []}
		var wrapper struct {
			Items []togglTimeEntryResponse `json:"items"`
		}
		if err2 := json.Unmarshal(resp, &wrapper); err2 != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}
		items = wrapper.Items
	}

	// Collect project IDs that need names
	projectIDsNeedingNames := make(map[int]bool)
	for _, item := range items {
		pid := getProjectID(item)
		if pid != nil && item.ProjectName == nil {
			projectIDsNeedingNames[*pid] = true
		}
	}

	// Fetch project names if needed
	var projectNames map[int]string
	if len(projectIDsNeedingNames) > 0 {
		projectNames, _ = c.fetchProjectNames(ctx) // Gracefully handle errors
	}

	// Convert to domain objects
	entries := make([]domain.TogglTimeEntry, 0, len(items))
	for _, item := range items {
		entry := normalizeTimeEntry(item, projectNames)
		entries = append(entries, entry)
	}

	return entries, nil
}

// fetchProjectNames fetches all projects for the user
func (c *TogglClient) fetchProjectNames(ctx context.Context) (map[int]string, error) {
	url := togglAPIBase + "/me/projects"
	resp, err := c.doRequest(ctx, url)
	if err != nil {
		return nil, err
	}

	// Handle both array and {items: []} response formats
	var projects []togglProjectResponse
	if err := json.Unmarshal(resp, &projects); err != nil {
		var wrapper struct {
			Items []togglProjectResponse `json:"items"`
		}
		if err2 := json.Unmarshal(resp, &wrapper); err2 != nil {
			return nil, fmt.Errorf("failed to parse projects: %w", err)
		}
		projects = wrapper.Items
	}

	names := make(map[int]string)
	for _, p := range projects {
		names[p.ID] = p.Name
	}

	return names, nil
}

func (c *TogglClient) doRequest(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	// Basic auth: token:api_token
	auth := base64.StdEncoding.EncodeToString([]byte(c.token + ":api_token"))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 402 {
		return nil, fmt.Errorf("Toggl request limit reached")
	}
	if resp.StatusCode == 403 {
		return nil, fmt.Errorf("invalid Toggl token")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Toggl API error: %d", resp.StatusCode)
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

func getProjectID(item togglTimeEntryResponse) *int {
	if item.ProjectID != nil {
		return item.ProjectID
	}
	return item.PID
}

func normalizeTimeEntry(item togglTimeEntryResponse, projectNames map[int]string) domain.TogglTimeEntry {
	entry := domain.TogglTimeEntry{
		ID:       item.ID,
		Duration: item.Duration,
	}

	if item.Description != nil {
		entry.Description = *item.Description
	} else {
		entry.Description = "No description"
	}

	// Parse start time
	if t, err := time.Parse(time.RFC3339, item.Start); err == nil {
		entry.Start = t
	}

	// Parse stop time
	if item.Stop != nil && *item.Stop != "" {
		if t, err := time.Parse(time.RFC3339, *item.Stop); err == nil {
			entry.Stop = &t
		}
	}

	// Get project ID
	pid := getProjectID(item)
	entry.ProjectID = pid

	// Get project name
	if item.ProjectName != nil {
		entry.ProjectName = *item.ProjectName
	} else if pid != nil && projectNames != nil {
		if name, ok := projectNames[*pid]; ok {
			entry.ProjectName = name
		}
	}
	if entry.ProjectName == "" {
		entry.ProjectName = "No project"
	}

	return entry
}
