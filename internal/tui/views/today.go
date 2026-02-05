package views

import (
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/components"
)

// TodayView displays today's tasks
type TodayView struct {
	TaskList components.TaskListModel
}

// NewTodayView creates a new today view
func NewTodayView() *TodayView {
	return &TodayView{
		TaskList: components.NewTaskList("Today", nil),
	}
}

// UpdateTasks updates the task list
func (v *TodayView) UpdateTasks(tasks []domain.Task) {
	todayTasks := domain.GetTodayTasks(tasks)
	v.TaskList.SetTasks(todayTasks)
}

// SetSize sets the view dimensions
func (v *TodayView) SetSize(width, height int) {
	v.TaskList.SetSize(width, height)
}

// SelectedTask returns the selected task
func (v *TodayView) SelectedTask() *domain.Task {
	return v.TaskList.SelectedTask()
}
