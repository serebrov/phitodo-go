package components

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/styles"
)

// TaskFormMode represents the form mode
type TaskFormMode int

const (
	TaskFormModeCreate TaskFormMode = iota
	TaskFormModeEdit
)

// TaskFormField represents which field is focused
type TaskFormField int

const (
	TaskFormFieldTitle TaskFormField = iota
	TaskFormFieldDueDate
	TaskFormFieldPriority
	TaskFormFieldKind
	TaskFormFieldNotes
	TaskFormFieldSubmit
	TaskFormFieldCancel
)

// TaskFormKeyMap defines keyboard shortcuts
type TaskFormKeyMap struct {
	Submit key.Binding
	Cancel key.Binding
	Next   key.Binding
	Prev   key.Binding
}

// DefaultTaskFormKeyMap returns default key bindings
func DefaultTaskFormKeyMap() TaskFormKeyMap {
	return TaskFormKeyMap{
		Submit: key.NewBinding(
			key.WithKeys("ctrl+s"),
			key.WithHelp("ctrl+s", "save"),
		),
		Cancel: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel"),
		),
		Next: key.NewBinding(
			key.WithKeys("tab", "down"),
			key.WithHelp("tab", "next field"),
		),
		Prev: key.NewBinding(
			key.WithKeys("shift+tab", "up"),
			key.WithHelp("shift+tab", "prev field"),
		),
	}
}

// TaskFormResult is emitted when the form is submitted or cancelled
type TaskFormResult struct {
	Submitted bool
	Task      domain.Task
}

// TaskFormModel represents a task creation/edit form
type TaskFormModel struct {
	Mode           TaskFormMode
	Task           domain.Task
	TitleInput     textinput.Model
	DueDateInput   textinput.Model
	NotesInput     textinput.Model
	FocusedField   TaskFormField
	PriorityIndex  int
	KindIndex      int
	KeyMap         TaskFormKeyMap
	Width          int
	Height         int
	Priorities     []domain.TaskPriority
	Kinds          []domain.TaskKind
}

// NewTaskForm creates a new task form
func NewTaskForm(mode TaskFormMode, task *domain.Task) TaskFormModel {
	titleInput := textinput.New()
	titleInput.Placeholder = "Task title..."
	titleInput.Focus()
	titleInput.Width = 50

	dueDateInput := textinput.New()
	dueDateInput.Placeholder = "Due date (YYYY-MM-DD, today, tomorrow, next monday...)"
	dueDateInput.Width = 50

	notesInput := textinput.New()
	notesInput.Placeholder = "Notes..."
	notesInput.Width = 50

	priorities := []domain.TaskPriority{
		domain.TaskPriorityNone,
		domain.TaskPriorityLow,
		domain.TaskPriorityMedium,
		domain.TaskPriorityHigh,
	}

	kinds := []domain.TaskKind{
		domain.TaskKindTask,
		domain.TaskKindBug,
		domain.TaskKindFeature,
		domain.TaskKindChore,
	}

	m := TaskFormModel{
		Mode:         mode,
		TitleInput:   titleInput,
		DueDateInput: dueDateInput,
		NotesInput:   notesInput,
		FocusedField: TaskFormFieldTitle,
		KeyMap:       DefaultTaskFormKeyMap(),
		Priorities:   priorities,
		Kinds:        kinds,
	}

	// Populate from existing task if editing
	if task != nil {
		m.Task = *task
		m.TitleInput.SetValue(task.Title)
		m.NotesInput.SetValue(task.Notes)

		if task.DueDate != nil {
			m.DueDateInput.SetValue(task.DueDate.Format("2006-01-02"))
		}

		// Find priority index
		for i, p := range priorities {
			if p == task.Priority {
				m.PriorityIndex = i
				break
			}
		}

		// Find kind index
		for i, k := range kinds {
			if k == task.Kind {
				m.KindIndex = i
				break
			}
		}
	} else {
		m.Task = domain.CreateEmptyTask("")
	}

	return m
}

// SetSize updates dimensions
func (m *TaskFormModel) SetSize(width, height int) {
	m.Width = width
	m.Height = height
	m.TitleInput.Width = width - 20
	m.DueDateInput.Width = width - 20
	m.NotesInput.Width = width - 20
}

// Init implements tea.Model
func (m TaskFormModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update implements tea.Model
func (m TaskFormModel) Update(msg tea.Msg) (TaskFormModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.KeyMap.Cancel):
			return m, func() tea.Msg {
				return TaskFormResult{Submitted: false}
			}

		case key.Matches(msg, m.KeyMap.Submit):
			return m, m.submit()

		case key.Matches(msg, m.KeyMap.Next):
			m.nextField()
			return m, nil

		case key.Matches(msg, m.KeyMap.Prev):
			m.prevField()
			return m, nil

		case msg.String() == "enter":
			if m.FocusedField == TaskFormFieldSubmit {
				return m, m.submit()
			} else if m.FocusedField == TaskFormFieldCancel {
				return m, func() tea.Msg {
					return TaskFormResult{Submitted: false}
				}
			}
			m.nextField()
			return m, nil

		case msg.String() == "left", msg.String() == "h":
			if m.FocusedField == TaskFormFieldPriority && m.PriorityIndex > 0 {
				m.PriorityIndex--
			} else if m.FocusedField == TaskFormFieldKind && m.KindIndex > 0 {
				m.KindIndex--
			}
			return m, nil

		case msg.String() == "right", msg.String() == "l":
			if m.FocusedField == TaskFormFieldPriority && m.PriorityIndex < len(m.Priorities)-1 {
				m.PriorityIndex++
			} else if m.FocusedField == TaskFormFieldKind && m.KindIndex < len(m.Kinds)-1 {
				m.KindIndex++
			}
			return m, nil
		}
	}

	// Update focused input
	switch m.FocusedField {
	case TaskFormFieldTitle:
		m.TitleInput, cmd = m.TitleInput.Update(msg)
	case TaskFormFieldDueDate:
		m.DueDateInput, cmd = m.DueDateInput.Update(msg)
	case TaskFormFieldNotes:
		m.NotesInput, cmd = m.NotesInput.Update(msg)
	}

	return m, cmd
}

func (m *TaskFormModel) nextField() {
	m.blurCurrent()
	m.FocusedField = (m.FocusedField + 1) % (TaskFormFieldCancel + 1)
	m.focusCurrent()
}

func (m *TaskFormModel) prevField() {
	m.blurCurrent()
	if m.FocusedField == 0 {
		m.FocusedField = TaskFormFieldCancel
	} else {
		m.FocusedField--
	}
	m.focusCurrent()
}

func (m *TaskFormModel) blurCurrent() {
	switch m.FocusedField {
	case TaskFormFieldTitle:
		m.TitleInput.Blur()
	case TaskFormFieldDueDate:
		m.DueDateInput.Blur()
	case TaskFormFieldNotes:
		m.NotesInput.Blur()
	}
}

func (m *TaskFormModel) focusCurrent() {
	switch m.FocusedField {
	case TaskFormFieldTitle:
		m.TitleInput.Focus()
	case TaskFormFieldDueDate:
		m.DueDateInput.Focus()
	case TaskFormFieldNotes:
		m.NotesInput.Focus()
	}
}

func (m *TaskFormModel) submit() tea.Cmd {
	// Validate
	title := strings.TrimSpace(m.TitleInput.Value())
	if title == "" {
		return nil // Don't submit without title
	}

	// Build task
	m.Task.Title = title
	m.Task.Notes = m.NotesInput.Value()
	m.Task.Priority = m.Priorities[m.PriorityIndex]
	if m.KindIndex > 0 {
		m.Task.Kind = m.Kinds[m.KindIndex]
	}

	// Parse due date
	dueDateStr := strings.TrimSpace(m.DueDateInput.Value())
	if dueDateStr != "" {
		if dueDate := parseDateInput(dueDateStr); dueDate != nil {
			m.Task.DueDate = dueDate
			if m.Task.Status == domain.TaskStatusInbox {
				m.Task.Status = domain.TaskStatusScheduled
			}
		}
	}

	m.Task.UpdatedAt = time.Now()

	return func() tea.Msg {
		return TaskFormResult{
			Submitted: true,
			Task:      m.Task,
		}
	}
}

// parseDateInput parses smart date input
func parseDateInput(input string) *time.Time {
	input = strings.ToLower(strings.TrimSpace(input))
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	switch input {
	case "today":
		return &today
	case "tomorrow":
		t := today.AddDate(0, 0, 1)
		return &t
	case "next week":
		t := today.AddDate(0, 0, 7)
		return &t
	}

	// Day of week parsing
	days := map[string]time.Weekday{
		"monday":    time.Monday,
		"tuesday":   time.Tuesday,
		"wednesday": time.Wednesday,
		"thursday":  time.Thursday,
		"friday":    time.Friday,
		"saturday":  time.Saturday,
		"sunday":    time.Sunday,
	}

	// Check for "next <day>"
	for dayName, weekday := range days {
		if input == dayName || input == "next "+dayName {
			daysUntil := int(weekday - today.Weekday())
			if daysUntil <= 0 {
				daysUntil += 7
			}
			t := today.AddDate(0, 0, daysUntil)
			return &t
		}
	}

	// Try parsing as date
	formats := []string{
		"2006-01-02",
		"01/02/2006",
		"01-02-2006",
		"Jan 2",
		"January 2",
		"Jan 2, 2006",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, input); err == nil {
			// If year is 0, use current year
			if t.Year() == 0 {
				t = time.Date(now.Year(), t.Month(), t.Day(), 0, 0, 0, 0, now.Location())
				// If the date has passed, use next year
				if t.Before(today) {
					t = t.AddDate(1, 0, 0)
				}
			}
			return &t
		}
	}

	return nil
}

// View implements tea.Model
func (m TaskFormModel) View() string {
	var b strings.Builder

	// Title
	title := "Create Task"
	if m.Mode == TaskFormModeEdit {
		title = "Edit Task"
	}
	b.WriteString(styles.DialogTitleStyle.Render(title))
	b.WriteString("\n\n")

	// Title field
	b.WriteString(m.renderField("Title", m.TitleInput.View(), m.FocusedField == TaskFormFieldTitle))
	b.WriteString("\n")

	// Due date field
	b.WriteString(m.renderField("Due Date", m.DueDateInput.View(), m.FocusedField == TaskFormFieldDueDate))
	b.WriteString("\n")

	// Priority selector
	priorityValue := m.renderPrioritySelector()
	b.WriteString(m.renderField("Priority", priorityValue, m.FocusedField == TaskFormFieldPriority))
	b.WriteString("\n")

	// Kind selector
	kindValue := m.renderKindSelector()
	b.WriteString(m.renderField("Kind", kindValue, m.FocusedField == TaskFormFieldKind))
	b.WriteString("\n")

	// Notes field
	b.WriteString(m.renderField("Notes", m.NotesInput.View(), m.FocusedField == TaskFormFieldNotes))
	b.WriteString("\n\n")

	// Buttons
	submitStyle := styles.HelpDescStyle
	if m.FocusedField == TaskFormFieldSubmit {
		submitStyle = styles.HighPriorityStyle
	}
	b.WriteString(submitStyle.Render("[ Save ]"))
	b.WriteString("  ")

	cancelStyle := styles.HelpDescStyle
	if m.FocusedField == TaskFormFieldCancel {
		cancelStyle = styles.HighPriorityStyle
	}
	b.WriteString(cancelStyle.Render("[ Cancel ]"))

	b.WriteString("\n\n")
	b.WriteString(styles.HelpDescStyle.Render("Tab: next field • Ctrl+S: save • Esc: cancel"))

	return styles.DialogStyle.Render(b.String())
}

func (m TaskFormModel) renderField(label, value string, focused bool) string {
	labelStyle := styles.FormLabelStyle
	if focused {
		labelStyle = labelStyle.Foreground(styles.Primary)
	}

	return labelStyle.Render(label+":") + "\n" + value
}

func (m TaskFormModel) renderPrioritySelector() string {
	var parts []string
	for i, p := range m.Priorities {
		label := string(p)
		if label == "" {
			label = "none"
		}

		style := styles.HelpDescStyle
		if i == m.PriorityIndex {
			style = styles.GetPriorityStyle(label).Bold(true)
			label = "[" + label + "]"
		}
		parts = append(parts, style.Render(label))
	}

	result := strings.Join(parts, "  ")
	if m.FocusedField == TaskFormFieldPriority {
		result += styles.HelpDescStyle.Render("  ←/→ to change")
	}
	return result
}

func (m TaskFormModel) renderKindSelector() string {
	var parts []string
	for i, k := range m.Kinds {
		label := string(k)

		style := styles.HelpDescStyle
		if i == m.KindIndex {
			style = style.Bold(true).Foreground(styles.Secondary)
			label = "[" + label + "]"
		}
		parts = append(parts, style.Render(label))
	}

	result := strings.Join(parts, "  ")
	if m.FocusedField == TaskFormFieldKind {
		result += styles.HelpDescStyle.Render("  ←/→ to change")
	}
	return result
}
