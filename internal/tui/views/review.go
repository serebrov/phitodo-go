package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/styles"
	"github.com/sebherzinger/phitodo-tui/internal/utils"
)

// ReviewSection represents which section is focused
type ReviewSection int

const (
	ReviewSectionOverdue ReviewSection = iota
	ReviewSectionStale
)

// ReviewView displays items needing review
type ReviewView struct {
	OverdueTasks  []domain.Task
	StaleProjects []domain.Project
	Section       ReviewSection
	Cursor        int
	Width         int
	Height        int
	StaleDays     int
}

// NewReviewView creates a new review view
func NewReviewView() *ReviewView {
	return &ReviewView{
		Section:   ReviewSectionOverdue,
		StaleDays: 7,
	}
}

// UpdateData updates the review data
func (v *ReviewView) UpdateData(tasks []domain.Task, projects []domain.Project) {
	summary := domain.BuildReviewSummary(tasks, projects, v.StaleDays)
	v.OverdueTasks = summary.OverdueTasks
	v.StaleProjects = summary.StaleProjects
	v.Cursor = 0
}

// SetSize sets the view dimensions
func (v *ReviewView) SetSize(width, height int) {
	v.Width = width
	v.Height = height
}

// Update handles messages
func (v *ReviewView) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("tab"))):
			v.nextSection()
		case key.Matches(msg, key.NewBinding(key.WithKeys("shift+tab"))):
			v.prevSection()
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
			v.moveUp()
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
			v.moveDown()
		}
	}
	return nil
}

func (v *ReviewView) nextSection() {
	v.Section = (v.Section + 1) % 2
	v.Cursor = 0
}

func (v *ReviewView) prevSection() {
	if v.Section == 0 {
		v.Section = 1
	} else {
		v.Section--
	}
	v.Cursor = 0
}

func (v *ReviewView) moveUp() {
	if v.Cursor > 0 {
		v.Cursor--
	}
}

func (v *ReviewView) moveDown() {
	maxCursor := v.currentListLength() - 1
	if v.Cursor < maxCursor {
		v.Cursor++
	}
}

func (v *ReviewView) currentListLength() int {
	switch v.Section {
	case ReviewSectionOverdue:
		return len(v.OverdueTasks)
	case ReviewSectionStale:
		return len(v.StaleProjects)
	}
	return 0
}

// SelectedTask returns the selected overdue task
func (v *ReviewView) SelectedTask() *domain.Task {
	if v.Section != ReviewSectionOverdue {
		return nil
	}
	if v.Cursor >= 0 && v.Cursor < len(v.OverdueTasks) {
		return &v.OverdueTasks[v.Cursor]
	}
	return nil
}

// View renders the view
func (v *ReviewView) View() string {
	var b strings.Builder

	b.WriteString(styles.SectionHeaderStyle.Render("Review"))
	b.WriteString("\n\n")

	// Tabs
	b.WriteString(v.renderTabs())
	b.WriteString("\n\n")

	// Current section content
	switch v.Section {
	case ReviewSectionOverdue:
		b.WriteString(v.renderOverdueTasks())
	case ReviewSectionStale:
		b.WriteString(v.renderStaleProjects())
	}

	b.WriteString("\n")
	b.WriteString(styles.HelpDescStyle.Render("Tab: switch section"))

	return b.String()
}

func (v *ReviewView) renderTabs() string {
	tabs := []struct {
		label   string
		section ReviewSection
		count   int
	}{
		{"Overdue Tasks", ReviewSectionOverdue, len(v.OverdueTasks)},
		{"Stale Projects", ReviewSectionStale, len(v.StaleProjects)},
	}

	var parts []string
	for _, tab := range tabs {
		label := fmt.Sprintf("%s (%d)", tab.label, tab.count)
		style := styles.InactiveTabStyle
		if tab.section == v.Section {
			style = styles.ActiveTabStyle
		}
		parts = append(parts, style.Render(label))
	}

	return strings.Join(parts, "  ")
}

func (v *ReviewView) renderOverdueTasks() string {
	if len(v.OverdueTasks) == 0 {
		return styles.SuccessStyle.Render("No overdue tasks!")
	}

	var b strings.Builder
	for i, task := range v.OverdueTasks {
		selected := i == v.Cursor
		line := v.renderTaskItem(task, selected)
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

func (v *ReviewView) renderTaskItem(task domain.Task, selected bool) string {
	var parts []string

	if selected {
		parts = append(parts, styles.HighPriorityStyle.Render(">"))
	} else {
		parts = append(parts, " ")
	}

	// Title
	maxWidth := v.Width - 40
	title := task.Title
	if len(title) > maxWidth && maxWidth > 0 {
		title = title[:maxWidth-3] + "..."
	}
	parts = append(parts, styles.TaskTitleStyle.Render(title))

	// Due date (will be overdue)
	if task.DueDate != nil {
		dueDateLabel := utils.FormatDueDateLabel(task.DueDate)
		parts = append(parts, styles.OverdueDateStyle.Render(dueDateLabel))
	}

	// Priority
	if task.Priority != domain.TaskPriorityNone && task.Priority != "" {
		parts = append(parts, styles.GetPriorityIndicator(string(task.Priority)))
	}

	line := strings.Join(parts, " ")
	if selected {
		return styles.SelectedTaskStyle.Render(line)
	}
	return line
}

func (v *ReviewView) renderStaleProjects() string {
	if len(v.StaleProjects) == 0 {
		return styles.SuccessStyle.Render("No stale projects!")
	}

	var b strings.Builder
	for i, project := range v.StaleProjects {
		selected := i == v.Cursor
		line := v.renderProjectItem(project, selected)
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

func (v *ReviewView) renderProjectItem(project domain.Project, selected bool) string {
	var parts []string

	if selected {
		parts = append(parts, styles.HighPriorityStyle.Render(">"))
	} else {
		parts = append(parts, " ")
	}

	// Name
	parts = append(parts, styles.TogglProjectStyle.Render(project.Name))

	// Last updated
	lastUpdated := fmt.Sprintf("Last updated: %s", project.UpdatedAt.Format("Jan 2, 2006"))
	parts = append(parts, styles.HelpDescStyle.Render(lastUpdated))

	line := strings.Join(parts, " ")
	if selected {
		return styles.SelectedTaskStyle.Render(line)
	}
	return line
}
