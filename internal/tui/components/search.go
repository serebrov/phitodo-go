package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/styles"
)

// SearchResultMsg is sent when search results are ready
type SearchResultMsg struct {
	Tasks []domain.Task
}

// SearchCancelledMsg is sent when search is cancelled
type SearchCancelledMsg struct{}

// SearchModel represents a search component
type SearchModel struct {
	Input        textinput.Model
	AllTasks     []domain.Task
	Results      []domain.Task
	Cursor       int
	Active       bool
	Width        int
	Height       int
}

// NewSearch creates a new search component
func NewSearch() SearchModel {
	input := textinput.New()
	input.Placeholder = "Search tasks..."
	input.Width = 50
	input.Focus()

	return SearchModel{
		Input:  input,
		Active: false,
	}
}

// SetTasks sets the tasks to search through
func (m *SearchModel) SetTasks(tasks []domain.Task) {
	m.AllTasks = tasks
	m.search()
}

// Open opens the search
func (m *SearchModel) Open() {
	m.Active = true
	m.Input.SetValue("")
	m.Input.Focus()
	m.Cursor = 0
	m.Results = nil
}

// Close closes the search
func (m *SearchModel) Close() {
	m.Active = false
	m.Input.Blur()
}

// SetSize updates dimensions
func (m *SearchModel) SetSize(width, height int) {
	m.Width = width
	m.Height = height
	m.Input.Width = width - 10
}

// SelectedTask returns the selected task
func (m *SearchModel) SelectedTask() *domain.Task {
	if m.Cursor >= 0 && m.Cursor < len(m.Results) {
		return &m.Results[m.Cursor]
	}
	return nil
}

// Init implements tea.Model
func (m SearchModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update implements tea.Model
func (m SearchModel) Update(msg tea.Msg) (SearchModel, tea.Cmd) {
	if !m.Active {
		return m, nil
	}

	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("esc"))):
			m.Close()
			return m, func() tea.Msg { return SearchCancelledMsg{} }

		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if m.SelectedTask() != nil {
				m.Close()
				return m, func() tea.Msg {
					return SearchResultMsg{Tasks: m.Results}
				}
			}
			return m, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "ctrl+p"))):
			if m.Cursor > 0 {
				m.Cursor--
			}
			return m, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "ctrl+n"))):
			if m.Cursor < len(m.Results)-1 {
				m.Cursor++
			}
			return m, nil
		}
	}

	// Update text input
	m.Input, cmd = m.Input.Update(msg)
	m.search()

	return m, cmd
}

func (m *SearchModel) search() {
	query := strings.ToLower(strings.TrimSpace(m.Input.Value()))
	if query == "" {
		m.Results = nil
		m.Cursor = 0
		return
	}

	var results []domain.Task
	for _, task := range m.AllTasks {
		if task.Deleted {
			continue
		}

		// Search in title and notes
		titleMatch := strings.Contains(strings.ToLower(task.Title), query)
		notesMatch := strings.Contains(strings.ToLower(task.Notes), query)

		if titleMatch || notesMatch {
			results = append(results, task)
		}
	}

	m.Results = results
	if m.Cursor >= len(results) {
		m.Cursor = max(0, len(results)-1)
	}
}

// View implements tea.Model
func (m SearchModel) View() string {
	if !m.Active {
		return ""
	}

	var b strings.Builder

	b.WriteString(styles.FormLabelStyle.Render("Search:"))
	b.WriteString("\n")
	b.WriteString(m.Input.View())
	b.WriteString("\n\n")

	if len(m.Results) == 0 {
		if m.Input.Value() != "" {
			b.WriteString(styles.HelpDescStyle.Render("No tasks found"))
		}
	} else {
		b.WriteString(styles.HelpDescStyle.Render(
			fmt.Sprintf("%d results", len(m.Results))))
		b.WriteString("\n\n")

		// Show up to 10 results
		maxResults := 10
		if len(m.Results) < maxResults {
			maxResults = len(m.Results)
		}

		for i := 0; i < maxResults; i++ {
			task := m.Results[i]
			selected := i == m.Cursor

			var parts []string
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
			parts = append(parts, titleStyle.Render(task.Title))

			// Status badge
			parts = append(parts, styles.GetStatusStyle(string(task.Status)).Render("["+string(task.Status)+"]"))

			line := strings.Join(parts, " ")
			if selected {
				line = styles.SelectedTaskStyle.Render(line)
			}
			b.WriteString(line)
			b.WriteString("\n")
		}

		if len(m.Results) > maxResults {
			b.WriteString(styles.HelpDescStyle.Render(
				"... and more"))
		}
	}

	b.WriteString("\n")
	b.WriteString(styles.HelpDescStyle.Render("↑/↓: navigate • Enter: select • Esc: cancel"))

	return styles.DialogStyle.Render(b.String())
}
