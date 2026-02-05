package views

import (
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/components"
)

// CompletedView displays completed tasks
type CompletedView struct {
	TaskList components.TaskListModel
}

// NewCompletedView creates a new completed view
func NewCompletedView() *CompletedView {
	return &CompletedView{
		TaskList: components.NewTaskList("Completed", nil),
	}
}

// UpdateTasks updates the task list
func (v *CompletedView) UpdateTasks(tasks []domain.Task) {
	completedTasks := domain.GetCompletedTasks(tasks)
	v.TaskList.SetTasks(completedTasks)
}

// SetSize sets the view dimensions
func (v *CompletedView) SetSize(width, height int) {
	v.TaskList.SetSize(width, height)
}

// SelectedTask returns the selected task
func (v *CompletedView) SelectedTask() *domain.Task {
	return v.TaskList.SelectedTask()
}
