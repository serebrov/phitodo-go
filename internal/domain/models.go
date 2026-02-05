package domain

import (
	"time"
)

// TaskStatus represents the current status of a task
type TaskStatus string

const (
	TaskStatusInbox     TaskStatus = "inbox"
	TaskStatusActive    TaskStatus = "active"
	TaskStatusScheduled TaskStatus = "scheduled"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// TaskPriority represents the priority level of a task
type TaskPriority string

const (
	TaskPriorityNone   TaskPriority = "none"
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
)

// TaskKind represents the type/category of a task
type TaskKind string

const (
	TaskKindTask         TaskKind = "task"
	TaskKindBug          TaskKind = "bug"
	TaskKindFeature      TaskKind = "feature"
	TaskKindChore        TaskKind = "chore"
	TaskKindGitHubIssue  TaskKind = "gh:issue"
	TaskKindGitHubPR     TaskKind = "gh:pr"
	TaskKindGitHubReview TaskKind = "gh:review"
)

// TaskSize represents the estimated size/effort of a task
type TaskSize string

const (
	TaskSizeXS TaskSize = "xs"
	TaskSizeS  TaskSize = "s"
	TaskSizeM  TaskSize = "m"
	TaskSizeL  TaskSize = "l"
)

// Task represents a task item
type Task struct {
	ID           string       `json:"id"`
	Title        string       `json:"title"`
	Notes        string       `json:"notes,omitempty"`
	CreatedAt    time.Time    `json:"createdAt"`
	UpdatedAt    time.Time    `json:"updatedAt"`
	DueDate      *time.Time   `json:"dueDate,omitempty"`
	StartDate    *time.Time   `json:"startDate,omitempty"`
	CompletedAt  *time.Time   `json:"completedAt,omitempty"`
	ProjectID    string       `json:"projectId,omitempty"`
	SectionID    string       `json:"sectionId,omitempty"`
	ParentTaskID string       `json:"parentTaskId,omitempty"`
	Priority     TaskPriority `json:"priority"`
	Tags         []string     `json:"tags"`
	Status       TaskStatus   `json:"status"`
	RepeatRule   string       `json:"repeatRule,omitempty"`
	Reminders    []Reminder   `json:"reminders"`
	OrderIndex   int64        `json:"orderIndex"`
	Deleted      bool         `json:"deleted,omitempty"`
	Kind         TaskKind     `json:"kind,omitempty"`
	Size         TaskSize     `json:"size,omitempty"`
	Assignee     string       `json:"assignee,omitempty"`
	ContextURL   string       `json:"contextUrl,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// Reminder represents a reminder for a task
type Reminder struct {
	ID          string     `json:"id"`
	TaskID      string     `json:"taskId"`
	At          time.Time  `json:"at"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	CancelledAt *time.Time `json:"cancelledAt,omitempty"`
	Deleted     bool       `json:"deleted,omitempty"`
}

// Project represents a project/container for tasks
type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Color       string    `json:"color,omitempty"`
	Icon        string    `json:"icon,omitempty"`
	OrderIndex  int64     `json:"orderIndex"`
	IsInbox     bool      `json:"isInbox,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Deleted     bool      `json:"deleted,omitempty"`
}

// Tag represents a label/tag for tasks
type Tag struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Deleted   bool      `json:"deleted,omitempty"`
}

// Section represents a section within a project
type Section struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"projectId"`
	Name       string    `json:"name"`
	OrderIndex int64     `json:"orderIndex"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Deleted    bool      `json:"deleted,omitempty"`
}

// ViewCriteria defines the filters for displaying tasks
type ViewCriteria struct {
	Status     []TaskStatus   `json:"status,omitempty"`
	ProjectIDs []string       `json:"projectIds,omitempty"`
	TagIDs     []string       `json:"tagIds,omitempty"`
	DateRange  *DateRange     `json:"dateRange,omitempty"`
	Priorities []TaskPriority `json:"priorities,omitempty"`
	Kinds      []TaskKind     `json:"kinds,omitempty"`
	Sizes      []TaskSize     `json:"sizes,omitempty"`
	Assignee   string         `json:"assignee,omitempty"`
}

// DateRange represents a date range filter
type DateRange struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`
}

// ViewPreset represents a saved view configuration
type ViewPreset struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Criteria  ViewCriteria `json:"criteria"`
	CreatedAt time.Time    `json:"createdAt"`
	UpdatedAt time.Time    `json:"updatedAt"`
}

// GitHubIssue represents a GitHub issue or PR
type GitHubIssue struct {
	ID           int    `json:"id"`
	Number       int    `json:"number"`
	Title        string `json:"title"`
	HTMLURL      string `json:"html_url"`
	State        string `json:"state"`
	RepoFullName string `json:"repo_full_name"`
	UserLogin    string `json:"user_login,omitempty"`
	IsPR         bool   `json:"is_pr"`
}

// TogglTimeEntry represents a Toggl time entry
type TogglTimeEntry struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Duration    int       `json:"duration"` // seconds; negative = running
	Start       time.Time `json:"start"`
	Stop        *time.Time `json:"stop,omitempty"`
	ProjectID   *int      `json:"project_id,omitempty"`
	ProjectName string    `json:"project_name,omitempty"`
}

// EntryGroup groups time entries by title
type EntryGroup struct {
	Title        string           `json:"title"`
	Entries      []TogglTimeEntry `json:"entries"`
	TotalSeconds int              `json:"totalSeconds"`
}

// ProjectGroup groups time entries by project
type ProjectGroup struct {
	ProjectName  string       `json:"projectName"`
	TotalSeconds int          `json:"totalSeconds"`
	TitleGroups  []EntryGroup `json:"titleGroups"`
}

// ReviewSummary contains data for the review view
type ReviewSummary struct {
	OverdueTasks  []Task    `json:"overdueTasks"`
	StaleProjects []Project `json:"staleProjects"`
}
