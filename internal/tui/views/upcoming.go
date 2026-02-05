package views

import (
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/components"
)

// UpcomingView displays upcoming tasks
type UpcomingView struct {
	TaskList components.TaskListModel
}

// NewUpcomingView creates a new upcoming view
func NewUpcomingView() *UpcomingView {
	return &UpcomingView{
		TaskList: components.NewTaskList("Upcoming", nil),
	}
}

// UpdateTasks updates the task list
func (v *UpcomingView) UpdateTasks(tasks []domain.Task) {
	upcomingTasks := domain.GetUpcomingTasks(tasks)
	v.TaskList.SetTasks(upcomingTasks)
}

// SetSize sets the view dimensions
func (v *UpcomingView) SetSize(width, height int) {
	v.TaskList.SetSize(width, height)
}

// SelectedTask returns the selected task
func (v *UpcomingView) SelectedTask() *domain.Task {
	return v.TaskList.SelectedTask()
}
