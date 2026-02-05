package views

import (
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/components"
)

// AnytimeView displays anytime tasks (active tasks without due dates)
type AnytimeView struct {
	TaskList components.TaskListModel
}

// NewAnytimeView creates a new anytime view
func NewAnytimeView() *AnytimeView {
	return &AnytimeView{
		TaskList: components.NewTaskList("Anytime", nil),
	}
}

// UpdateTasks updates the task list
func (v *AnytimeView) UpdateTasks(tasks []domain.Task) {
	anytimeTasks := domain.GetAnytimeTasks(tasks)
	v.TaskList.SetTasks(anytimeTasks)
}

// SetSize sets the view dimensions
func (v *AnytimeView) SetSize(width, height int) {
	v.TaskList.SetSize(width, height)
}

// SelectedTask returns the selected task
func (v *AnytimeView) SelectedTask() *domain.Task {
	return v.TaskList.SelectedTask()
}
