package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CreateEmptyTask creates a new task with default values
func CreateEmptyTask(title string) Task {
	now := time.Now()
	return Task{
		ID:         uuid.New().String(),
		Title:      title,
		CreatedAt:  now,
		UpdatedAt:  now,
		Status:     TaskStatusInbox,
		Priority:   TaskPriorityNone,
		Tags:       []string{},
		Reminders:  []Reminder{},
		OrderIndex: now.UnixMilli(),
	}
}

// UpdateTaskStatus updates the task status and sets completedAt if completed
func UpdateTaskStatus(task *Task, status TaskStatus) {
	task.Status = status
	task.UpdatedAt = time.Now()

	if status == TaskStatusCompleted {
		now := time.Now()
		task.CompletedAt = &now
	} else {
		task.CompletedAt = nil
	}
}

// UpdateTaskPriority updates the task priority
func UpdateTaskPriority(task *Task, priority TaskPriority) {
	task.Priority = priority
	task.UpdatedAt = time.Now()
}

// UpdateTaskTitle updates the task title
func UpdateTaskTitle(task *Task, title string) {
	task.Title = title
	task.UpdatedAt = time.Now()
}

// UpdateTaskNotes updates the task notes
func UpdateTaskNotes(task *Task, notes string) {
	task.Notes = notes
	task.UpdatedAt = time.Now()
}

// UpdateTaskDueDate updates the task due date
func UpdateTaskDueDate(task *Task, dueDate *time.Time) {
	task.DueDate = dueDate
	task.UpdatedAt = time.Now()

	// If setting a due date and task is in inbox, move to scheduled
	if dueDate != nil && task.Status == TaskStatusInbox {
		task.Status = TaskStatusScheduled
	}
}

// UpdateTaskProject moves the task to a different project
func UpdateTaskProject(task *Task, projectID string) {
	task.ProjectID = projectID
	task.UpdatedAt = time.Now()
}

// UpdateTaskKind updates the task kind
func UpdateTaskKind(task *Task, kind TaskKind) {
	task.Kind = kind
	task.UpdatedAt = time.Now()
}

// UpdateTaskSize updates the task size
func UpdateTaskSize(task *Task, size TaskSize) {
	task.Size = size
	task.UpdatedAt = time.Now()
}

// ToggleTaskCompleted toggles task between completed and inbox status
func ToggleTaskCompleted(task *Task) {
	if task.Status == TaskStatusCompleted {
		UpdateTaskStatus(task, TaskStatusInbox)
	} else {
		UpdateTaskStatus(task, TaskStatusCompleted)
	}
}

// MarkTaskDeleted soft-deletes a task
func MarkTaskDeleted(task *Task) {
	task.Deleted = true
	task.UpdatedAt = time.Now()
}

// CreateProject creates a new project with default values
func CreateProject(name string) Project {
	now := time.Now()
	return Project{
		ID:         uuid.New().String(),
		Name:       name,
		CreatedAt:  now,
		UpdatedAt:  now,
		OrderIndex: now.UnixMilli(),
	}
}

// CreateTag creates a new tag with default values
func CreateTag(name string) Tag {
	now := time.Now()
	return Tag{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// CreateSection creates a new section in a project
func CreateSection(name, projectID string) Section {
	now := time.Now()
	return Section{
		ID:         uuid.New().String(),
		ProjectID:  projectID,
		Name:       name,
		CreatedAt:  now,
		UpdatedAt:  now,
		OrderIndex: now.UnixMilli(),
	}
}

// CreateTaskFromGitHubIssue creates a task from a GitHub issue
func CreateTaskFromGitHubIssue(issue GitHubIssue) Task {
	now := time.Now()

	kind := TaskKindGitHubIssue
	if issue.IsPR {
		kind = TaskKindGitHubPR
	}

	title := issue.Title
	if issue.RepoFullName != "" {
		title = "[" + issue.RepoFullName + "] " + issue.Title
	}

	return Task{
		ID:         uuid.New().String(),
		Title:      title,
		CreatedAt:  now,
		UpdatedAt:  now,
		Status:     TaskStatusInbox,
		Priority:   TaskPriorityNone,
		Kind:       kind,
		ContextURL: issue.HTMLURL,
		Tags:       []string{},
		Reminders:  []Reminder{},
		OrderIndex: now.UnixMilli(),
		Metadata: map[string]string{
			"github_id":     fmt.Sprintf("%d", issue.ID),
			"github_number": fmt.Sprintf("%d", issue.Number),
			"github_repo":   issue.RepoFullName,
		},
	}
}

// CreateTaskFromGitHubReview creates a task from a GitHub review request
func CreateTaskFromGitHubReview(pr GitHubIssue) Task {
	now := time.Now()

	title := "Review: " + pr.Title
	if pr.RepoFullName != "" {
		title = "[" + pr.RepoFullName + "] Review: " + pr.Title
	}

	return Task{
		ID:         uuid.New().String(),
		Title:      title,
		CreatedAt:  now,
		UpdatedAt:  now,
		Status:     TaskStatusInbox,
		Priority:   TaskPriorityMedium, // Reviews are usually important
		Kind:       TaskKindGitHubReview,
		ContextURL: pr.HTMLURL,
		Tags:       []string{},
		Reminders:  []Reminder{},
		OrderIndex: now.UnixMilli(),
		Metadata: map[string]string{
			"github_id":     fmt.Sprintf("%d", pr.ID),
			"github_number": fmt.Sprintf("%d", pr.Number),
			"github_repo":   pr.RepoFullName,
		},
	}
}
