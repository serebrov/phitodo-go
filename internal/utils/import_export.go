package utils

import (
	"encoding/json"
	"os"
	"time"

	"github.com/sebherzinger/phitodo-tui/internal/domain"
)

// ExportData represents the data export format
type ExportData struct {
	Version   string           `json:"version"`
	ExportedAt string          `json:"exportedAt"`
	Tasks     []domain.Task    `json:"tasks"`
	Projects  []domain.Project `json:"projects"`
	Tags      []domain.Tag     `json:"tags"`
	Sections  []domain.Section `json:"sections"`
}

// WebAppBackup represents the web app backup format (for import)
type WebAppBackup struct {
	Tasks    map[string]WebTask    `json:"tasks"`
	Projects map[string]WebProject `json:"projects"`
	Tags     map[string]WebTag     `json:"tags"`
	Sections map[string]WebSection `json:"sections,omitempty"`
}

// WebTask represents a task from the web app backup
type WebTask struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Notes        string   `json:"notes,omitempty"`
	CreatedAt    string   `json:"createdAt"`
	UpdatedAt    string   `json:"updatedAt"`
	DueDate      string   `json:"dueDate,omitempty"`
	StartDate    string   `json:"startDate,omitempty"`
	CompletedAt  string   `json:"completedAt,omitempty"`
	ProjectID    string   `json:"projectId,omitempty"`
	SectionID    string   `json:"sectionId,omitempty"`
	ParentTaskID string   `json:"parentTaskId,omitempty"`
	Priority     string   `json:"priority"`
	Tags         []string `json:"tags"`
	Status       string   `json:"status"`
	RepeatRule   string   `json:"repeatRule,omitempty"`
	OrderIndex   int64    `json:"orderIndex"`
	Deleted      bool     `json:"deleted,omitempty"`
	Kind         string   `json:"kind,omitempty"`
	Size         string   `json:"size,omitempty"`
	Assignee     string   `json:"assignee,omitempty"`
	ContextURL   string   `json:"contextUrl,omitempty"`
}

// WebProject represents a project from the web app backup
type WebProject struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Color       string `json:"color,omitempty"`
	Icon        string `json:"icon,omitempty"`
	OrderIndex  int64  `json:"orderIndex"`
	IsInbox     bool   `json:"isInbox,omitempty"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
	Deleted     bool   `json:"deleted,omitempty"`
}

// WebTag represents a tag from the web app backup
type WebTag struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color,omitempty"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Deleted   bool   `json:"deleted,omitempty"`
}

// WebSection represents a section from the web app backup
type WebSection struct {
	ID         string `json:"id"`
	ProjectID  string `json:"projectId"`
	Name       string `json:"name"`
	OrderIndex int64  `json:"orderIndex"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
	Deleted    bool   `json:"deleted,omitempty"`
}

// ExportToFile exports data to a JSON file
func ExportToFile(path string, tasks []domain.Task, projects []domain.Project, tags []domain.Tag, sections []domain.Section) error {
	data := ExportData{
		Version:    "1.0",
		ExportedAt: time.Now().Format(time.RFC3339),
		Tasks:      tasks,
		Projects:   projects,
		Tags:       tags,
		Sections:   sections,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, jsonData, 0644)
}

// ImportFromFile imports data from a phitodo-tui export file
func ImportFromFile(path string) (*ExportData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var export ExportData
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, err
	}

	return &export, nil
}

// ImportWebAppBackup imports data from a web app backup file
func ImportWebAppBackup(path string) (*ExportData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var backup WebAppBackup
	if err := json.Unmarshal(data, &backup); err != nil {
		return nil, err
	}

	result := &ExportData{
		Version:    "1.0",
		ExportedAt: time.Now().Format(time.RFC3339),
	}

	// Convert tasks
	for _, wt := range backup.Tasks {
		task := convertWebTask(wt)
		result.Tasks = append(result.Tasks, task)
	}

	// Convert projects
	for _, wp := range backup.Projects {
		project := convertWebProject(wp)
		result.Projects = append(result.Projects, project)
	}

	// Convert tags
	for _, wt := range backup.Tags {
		tag := convertWebTag(wt)
		result.Tags = append(result.Tags, tag)
	}

	// Convert sections
	for _, ws := range backup.Sections {
		section := convertWebSection(ws)
		result.Sections = append(result.Sections, section)
	}

	return result, nil
}

func convertWebTask(wt WebTask) domain.Task {
	task := domain.Task{
		ID:           wt.ID,
		Title:        wt.Title,
		Notes:        wt.Notes,
		ProjectID:    wt.ProjectID,
		SectionID:    wt.SectionID,
		ParentTaskID: wt.ParentTaskID,
		Priority:     domain.TaskPriority(wt.Priority),
		Tags:         wt.Tags,
		Status:       domain.TaskStatus(wt.Status),
		RepeatRule:   wt.RepeatRule,
		OrderIndex:   wt.OrderIndex,
		Deleted:      wt.Deleted,
		Kind:         domain.TaskKind(wt.Kind),
		Size:         domain.TaskSize(wt.Size),
		Assignee:     wt.Assignee,
		ContextURL:   wt.ContextURL,
		Reminders:    []domain.Reminder{},
	}

	if task.Tags == nil {
		task.Tags = []string{}
	}

	// Parse times
	task.CreatedAt = parseTime(wt.CreatedAt)
	task.UpdatedAt = parseTime(wt.UpdatedAt)

	if wt.DueDate != "" {
		t := parseDate(wt.DueDate)
		if !t.IsZero() {
			task.DueDate = &t
		}
	}

	if wt.StartDate != "" {
		t := parseDate(wt.StartDate)
		if !t.IsZero() {
			task.StartDate = &t
		}
	}

	if wt.CompletedAt != "" {
		t := parseTime(wt.CompletedAt)
		if !t.IsZero() {
			task.CompletedAt = &t
		}
	}

	return task
}

func convertWebProject(wp WebProject) domain.Project {
	return domain.Project{
		ID:          wp.ID,
		Name:        wp.Name,
		Description: wp.Description,
		Color:       wp.Color,
		Icon:        wp.Icon,
		OrderIndex:  wp.OrderIndex,
		IsInbox:     wp.IsInbox,
		CreatedAt:   parseTime(wp.CreatedAt),
		UpdatedAt:   parseTime(wp.UpdatedAt),
		Deleted:     wp.Deleted,
	}
}

func convertWebTag(wt WebTag) domain.Tag {
	return domain.Tag{
		ID:        wt.ID,
		Name:      wt.Name,
		Color:     wt.Color,
		CreatedAt: parseTime(wt.CreatedAt),
		UpdatedAt: parseTime(wt.UpdatedAt),
		Deleted:   wt.Deleted,
	}
}

func convertWebSection(ws WebSection) domain.Section {
	return domain.Section{
		ID:         ws.ID,
		ProjectID:  ws.ProjectID,
		Name:       ws.Name,
		OrderIndex: ws.OrderIndex,
		CreatedAt:  parseTime(ws.CreatedAt),
		UpdatedAt:  parseTime(ws.UpdatedAt),
		Deleted:    ws.Deleted,
	}
}

func parseTime(s string) time.Time {
	if s == "" {
		return time.Now()
	}

	// Try RFC3339 first
	t, err := time.Parse(time.RFC3339, s)
	if err == nil {
		return t
	}

	// Try other common formats
	formats := []string{
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
		"2006-01-02 15:04:05",
	}

	for _, format := range formats {
		t, err = time.Parse(format, s)
		if err == nil {
			return t
		}
	}

	return time.Now()
}

func parseDate(s string) time.Time {
	if s == "" {
		return time.Time{}
	}

	// Try common date formats
	formats := []string{
		"2006-01-02",
		"01/02/2006",
		"2006-01-02T15:04:05Z",
		time.RFC3339,
	}

	for _, format := range formats {
		t, err := time.Parse(format, s)
		if err == nil {
			return t
		}
	}

	return time.Time{}
}
