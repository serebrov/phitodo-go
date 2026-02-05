package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/styles"
	"github.com/sebherzinger/phitodo-tui/internal/utils"
)

// TaskListKeyMap defines keyboard shortcuts for the task list
type TaskListKeyMap struct {
	Up       key.Binding
	Down     key.Binding
	Select   key.Binding
	Toggle   key.Binding
	Delete   key.Binding
	Edit     key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	Home     key.Binding
	End      key.Binding
}

// DefaultTaskListKeyMap returns the default key bindings
func DefaultTaskListKeyMap() TaskListKeyMap {
	return TaskListKeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		Select: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "view details"),
		),
		Toggle: key.NewBinding(
			key.WithKeys(" ", "x"),
			key.WithHelp("space/x", "toggle complete"),
		),
		Delete: key.NewBinding(
			key.WithKeys("d", "backspace"),
			key.WithHelp("d", "delete"),
		),
		Edit: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "edit"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup", "ctrl+u"),
			key.WithHelp("pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown", "ctrl+d"),
			key.WithHelp("pgdown", "page down"),
		),
		Home: key.NewBinding(
			key.WithKeys("home", "g"),
			key.WithHelp("home/g", "go to top"),
		),
		End: key.NewBinding(
			key.WithKeys("end", "G"),
			key.WithHelp("end/G", "go to bottom"),
		),
	}
}

// TaskListModel represents a list of tasks
type TaskListModel struct {
	Tasks      []domain.Task
	Cursor     int
	Height     int
	Width      int
	ScrollOffset int
	KeyMap     TaskListKeyMap
	Title      string
	ShowCount  bool
}

// NewTaskList creates a new task list component
func NewTaskList(title string, tasks []domain.Task) TaskListModel {
	return TaskListModel{
		Tasks:     tasks,
		Cursor:    0,
		Height:    20,
		Width:     80,
		KeyMap:    DefaultTaskListKeyMap(),
		Title:     title,
		ShowCount: true,
	}
}

// SetTasks updates the task list
func (m *TaskListModel) SetTasks(tasks []domain.Task) {
	m.Tasks = tasks
	if m.Cursor >= len(tasks) {
		m.Cursor = max(0, len(tasks)-1)
	}
	m.ensureCursorVisible()
}

// SetSize updates the dimensions
func (m *TaskListModel) SetSize(width, height int) {
	m.Width = width
	m.Height = height
	m.ensureCursorVisible()
}

// SelectedTask returns the currently selected task
func (m *TaskListModel) SelectedTask() *domain.Task {
	if len(m.Tasks) == 0 || m.Cursor < 0 || m.Cursor >= len(m.Tasks) {
		return nil
	}
	return &m.Tasks[m.Cursor]
}

// Init implements tea.Model
func (m TaskListModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (m TaskListModel) Update(msg tea.Msg) (TaskListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.KeyMap.Up):
			m.moveUp()
		case key.Matches(msg, m.KeyMap.Down):
			m.moveDown()
		case key.Matches(msg, m.KeyMap.PageUp):
			m.pageUp()
		case key.Matches(msg, m.KeyMap.PageDown):
			m.pageDown()
		case key.Matches(msg, m.KeyMap.Home):
			m.Cursor = 0
			m.ensureCursorVisible()
		case key.Matches(msg, m.KeyMap.End):
			m.Cursor = max(0, len(m.Tasks)-1)
			m.ensureCursorVisible()
		}
	}
	return m, nil
}

func (m *TaskListModel) moveUp() {
	if m.Cursor > 0 {
		m.Cursor--
		m.ensureCursorVisible()
	}
}

func (m *TaskListModel) moveDown() {
	if m.Cursor < len(m.Tasks)-1 {
		m.Cursor++
		m.ensureCursorVisible()
	}
}

func (m *TaskListModel) pageUp() {
	visibleRows := m.Height - 4 // Account for header/footer
	m.Cursor = max(0, m.Cursor-visibleRows)
	m.ensureCursorVisible()
}

func (m *TaskListModel) pageDown() {
	visibleRows := m.Height - 4
	m.Cursor = min(len(m.Tasks)-1, m.Cursor+visibleRows)
	m.ensureCursorVisible()
}

func (m *TaskListModel) ensureCursorVisible() {
	visibleRows := m.Height - 4
	if visibleRows < 1 {
		visibleRows = 1
	}

	if m.Cursor < m.ScrollOffset {
		m.ScrollOffset = m.Cursor
	} else if m.Cursor >= m.ScrollOffset+visibleRows {
		m.ScrollOffset = m.Cursor - visibleRows + 1
	}
}

// View implements tea.Model
func (m TaskListModel) View() string {
	var b strings.Builder

	// Header
	header := m.Title
	if m.ShowCount {
		header = fmt.Sprintf("%s (%d tasks)", m.Title, len(m.Tasks))
	}
	b.WriteString(styles.SectionHeaderStyle.Render(header))
	b.WriteString("\n")

	// Empty state
	if len(m.Tasks) == 0 {
		b.WriteString(styles.EmptyStateStyle.Render("No tasks"))
		return b.String()
	}

	// Calculate visible range
	visibleRows := m.Height - 4
	if visibleRows < 1 {
		visibleRows = 1
	}

	start := m.ScrollOffset
	end := min(start+visibleRows, len(m.Tasks))

	// Render tasks
	for i := start; i < end; i++ {
		task := m.Tasks[i]
		line := m.renderTask(task, i == m.Cursor)
		b.WriteString(line)
		b.WriteString("\n")
	}

	// Scroll indicator
	if len(m.Tasks) > visibleRows {
		indicator := fmt.Sprintf(" [%d-%d of %d]", start+1, end, len(m.Tasks))
		b.WriteString(styles.HelpDescStyle.Render(indicator))
	}

	return b.String()
}

func (m TaskListModel) renderTask(task domain.Task, selected bool) string {
	var parts []string

	// Selection indicator
	if selected {
		parts = append(parts, styles.HighPriorityStyle.Render(">"))
	} else {
		parts = append(parts, " ")
	}

	// Checkbox
	isCompleted := task.Status == domain.TaskStatusCompleted
	parts = append(parts, styles.RenderCheckbox(isCompleted))

	// Title
	titleStyle := styles.TaskTitleStyle
	if isCompleted {
		titleStyle = styles.CompletedTaskTitleStyle
	}

	// Truncate title if needed
	maxTitleWidth := m.Width - 40 // Leave room for metadata
	title := task.Title
	if len(title) > maxTitleWidth && maxTitleWidth > 0 {
		title = title[:maxTitleWidth-3] + "..."
	}
	parts = append(parts, titleStyle.Render(title))

	// Priority indicator
	if task.Priority != domain.TaskPriorityNone && task.Priority != "" {
		parts = append(parts, styles.GetPriorityIndicator(string(task.Priority)))
	}

	// Due date
	if task.DueDate != nil && !isCompleted {
		dueDateLabel := utils.FormatDueDateLabel(task.DueDate)

		dateStyle := styles.DueDateStyle
		if strings.Contains(dueDateLabel, "Overdue") || strings.Contains(dueDateLabel, "yesterday") {
			dateStyle = styles.OverdueDateStyle
		} else if strings.Contains(dueDateLabel, "today") {
			dateStyle = styles.TodayDateStyle
		}

		parts = append(parts, dateStyle.Render(dueDateLabel))
	}

	// Kind indicator
	if task.Kind != "" {
		kindIndicator := getKindIndicator(task.Kind)
		parts = append(parts, styles.HelpDescStyle.Render(kindIndicator))
	}

	line := strings.Join(parts, " ")

	if selected {
		return styles.SelectedTaskStyle.Render(line)
	}
	return styles.TaskItemStyle.Render(line)
}

func getKindIndicator(kind domain.TaskKind) string {
	switch kind {
	case domain.TaskKindBug:
		return "[bug]"
	case domain.TaskKindFeature:
		return "[feat]"
	case domain.TaskKindChore:
		return "[chore]"
	case domain.TaskKindGitHubIssue:
		return "[gh:issue]"
	case domain.TaskKindGitHubPR:
		return "[gh:pr]"
	case domain.TaskKindGitHubReview:
		return "[gh:review]"
	default:
		return ""
	}
}

// HelpView returns help text for the task list
func (m TaskListModel) HelpView() string {
	var parts []string
	bindings := []key.Binding{
		m.KeyMap.Up,
		m.KeyMap.Down,
		m.KeyMap.Toggle,
		m.KeyMap.Select,
		m.KeyMap.Edit,
		m.KeyMap.Delete,
	}

	for _, b := range bindings {
		if b.Help().Key != "" {
			parts = append(parts, fmt.Sprintf("%s %s",
				styles.HelpKeyStyle.Render(b.Help().Key),
				styles.HelpDescStyle.Render(b.Help().Desc),
			))
		}
	}

	return strings.Join(parts, "  ")
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
