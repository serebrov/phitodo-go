package domain

import (
	"time"
)

// FilterTasks filters tasks based on the given criteria
func FilterTasks(tasks []Task, criteria ViewCriteria) []Task {
	var result []Task

	for _, task := range tasks {
		if matchesCriteria(task, criteria) {
			result = append(result, task)
		}
	}

	return result
}

func matchesCriteria(task Task, criteria ViewCriteria) bool {
	// Skip deleted tasks
	if task.Deleted {
		return false
	}

	// Status filtering
	if len(criteria.Status) > 0 {
		if !containsStatus(criteria.Status, task.Status) {
			return false
		}
	}

	// Priority filtering
	if len(criteria.Priorities) > 0 {
		if !containsPriority(criteria.Priorities, task.Priority) {
			return false
		}
	}

	// Kind filtering
	if len(criteria.Kinds) > 0 {
		if task.Kind == "" || !containsKind(criteria.Kinds, task.Kind) {
			return false
		}
	}

	// Size filtering
	if len(criteria.Sizes) > 0 {
		if task.Size == "" || !containsSize(criteria.Sizes, task.Size) {
			return false
		}
	}

	// Assignee filtering
	if criteria.Assignee != "" {
		if task.Assignee != criteria.Assignee {
			return false
		}
	}

	// Project filtering
	if len(criteria.ProjectIDs) > 0 {
		if task.ProjectID == "" || !containsString(criteria.ProjectIDs, task.ProjectID) {
			return false
		}
	}

	// Tag filtering (task must have at least one of the specified tags)
	if len(criteria.TagIDs) > 0 {
		if !hasAnyTag(task.Tags, criteria.TagIDs) {
			return false
		}
	}

	// Date range filtering
	if criteria.DateRange != nil {
		if criteria.DateRange.From != nil {
			if task.DueDate == nil || task.DueDate.Before(*criteria.DateRange.From) {
				return false
			}
		}
		if criteria.DateRange.To != nil {
			if task.DueDate == nil || task.DueDate.After(*criteria.DateRange.To) {
				return false
			}
		}
	}

	return true
}

// GetInboxTasks returns tasks with inbox status
func GetInboxTasks(tasks []Task) []Task {
	return FilterTasks(tasks, ViewCriteria{
		Status: []TaskStatus{TaskStatusInbox},
	})
}

// GetTodayTasks returns tasks due today or overdue
func GetTodayTasks(tasks []Task) []Task {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := today.Add(24*time.Hour - time.Nanosecond)

	var result []Task
	for _, task := range tasks {
		if task.Deleted {
			continue
		}
		// Include active, scheduled, or inbox tasks
		if task.Status == TaskStatusCompleted || task.Status == TaskStatusCancelled {
			continue
		}
		// Include if due today or overdue
		if task.DueDate != nil && !task.DueDate.After(endOfDay) {
			result = append(result, task)
		}
	}
	return result
}

// GetUpcomingTasks returns scheduled tasks due in the future
func GetUpcomingTasks(tasks []Task) []Task {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrow := today.Add(24 * time.Hour)

	var result []Task
	for _, task := range tasks {
		if task.Deleted {
			continue
		}
		if task.Status == TaskStatusCompleted || task.Status == TaskStatusCancelled {
			continue
		}
		// Include tasks due after today
		if task.DueDate != nil && !task.DueDate.Before(tomorrow) {
			result = append(result, task)
		}
	}
	return result
}

// GetAnytimeTasks returns active tasks without due dates
func GetAnytimeTasks(tasks []Task) []Task {
	var result []Task
	for _, task := range tasks {
		if task.Deleted {
			continue
		}
		// Include active tasks without due dates
		if task.Status == TaskStatusActive && task.DueDate == nil {
			result = append(result, task)
		}
	}
	return result
}

// GetCompletedTasks returns completed tasks
func GetCompletedTasks(tasks []Task) []Task {
	return FilterTasks(tasks, ViewCriteria{
		Status: []TaskStatus{TaskStatusCompleted},
	})
}

// GetOverdueTasks returns overdue tasks for review
func GetOverdueTasks(tasks []Task) []Task {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	var result []Task
	for _, task := range tasks {
		if task.Deleted {
			continue
		}
		if task.Status == TaskStatusCompleted || task.Status == TaskStatusCancelled {
			continue
		}
		if task.DueDate != nil && task.DueDate.Before(today) {
			result = append(result, task)
		}
	}
	return result
}

// GetStaleProjects returns projects not updated within staleDays
func GetStaleProjects(projects []Project, staleDays int) []Project {
	cutoff := time.Now().AddDate(0, 0, -staleDays)

	var result []Project
	for _, project := range projects {
		if project.Deleted {
			continue
		}
		if project.UpdatedAt.Before(cutoff) {
			result = append(result, project)
		}
	}
	return result
}

// BuildReviewSummary builds the review summary
func BuildReviewSummary(tasks []Task, projects []Project, staleDays int) ReviewSummary {
	return ReviewSummary{
		OverdueTasks:  GetOverdueTasks(tasks),
		StaleProjects: GetStaleProjects(projects, staleDays),
	}
}

// Helper functions

func containsStatus(slice []TaskStatus, item TaskStatus) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsPriority(slice []TaskPriority, item TaskPriority) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsKind(slice []TaskKind, item TaskKind) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsSize(slice []TaskSize, item TaskSize) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func hasAnyTag(taskTags, filterTags []string) bool {
	for _, tag := range taskTags {
		if containsString(filterTags, tag) {
			return true
		}
	}
	return false
}
