package views

import (
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/components"
)

// InboxView displays inbox tasks
type InboxView struct {
	TaskList components.TaskListModel
}

// NewInboxView creates a new inbox view
func NewInboxView() *InboxView {
	return &InboxView{
		TaskList: components.NewTaskList("Inbox", nil),
	}
}

// UpdateTasks updates the task list
func (v *InboxView) UpdateTasks(tasks []domain.Task) {
	inboxTasks := domain.GetInboxTasks(tasks)
	v.TaskList.SetTasks(inboxTasks)
}

// SetSize sets the view dimensions
func (v *InboxView) SetSize(width, height int) {
	v.TaskList.SetSize(width, height)
}

// SelectedTask returns the selected task
func (v *InboxView) SelectedTask() *domain.Task {
	return v.TaskList.SelectedTask()
}
