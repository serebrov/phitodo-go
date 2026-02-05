package styles

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors - Light theme with dark text
	Primary       = lipgloss.Color("#7C3AED") // Purple
	Secondary     = lipgloss.Color("#0891B2") // Darker Cyan
	Success       = lipgloss.Color("#059669") // Darker Green
	Warning       = lipgloss.Color("#D97706") // Darker Amber
	Danger        = lipgloss.Color("#DC2626") // Darker Red
	Muted         = lipgloss.Color("#6B7280") // Gray
	Text          = lipgloss.Color("#1F2937") // Dark text
	TextDim       = lipgloss.Color("#6B7280") // Dimmed text (gray)
	Background    = lipgloss.Color("#FFFFFF") // White background
	BackgroundAlt = lipgloss.Color("#F3F4F6") // Light gray for selection

	// Priority colors
	PriorityHigh   = Danger
	PriorityMedium = Warning
	PriorityLow    = Secondary
	PriorityNone   = Muted

	// Status colors
	StatusInbox     = Primary
	StatusActive    = Success
	StatusScheduled = Warning
	StatusCompleted = Muted
	StatusCancelled = Danger
)

// Base styles
var (
	// App container
	AppStyle = lipgloss.NewStyle().
			Padding(0, 1)

	// Header
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Primary).
			Padding(0, 1)

	// Tab bar
	TabBarStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(lipgloss.Color("#D1D5DB")).
			Padding(0, 1)

	TabStyle = lipgloss.NewStyle().
			Padding(0, 2)

	ActiveTabStyle = TabStyle.
			Bold(true).
			Foreground(Primary).
			Background(BackgroundAlt)

	InactiveTabStyle = TabStyle.
				Foreground(TextDim)

	// Task list
	TaskListStyle = lipgloss.NewStyle().
			Padding(1, 2)

	TaskItemStyle = lipgloss.NewStyle().
			Padding(0, 1)

	SelectedTaskStyle = TaskItemStyle.
				Background(BackgroundAlt).
				Bold(true)

	TaskTitleStyle = lipgloss.NewStyle().
			Foreground(Text)

	CompletedTaskTitleStyle = lipgloss.NewStyle().
				Foreground(TextDim).
				Strikethrough(true)

	// Task metadata
	DueDateStyle = lipgloss.NewStyle().
			Foreground(Muted).
			Italic(true)

	OverdueDateStyle = DueDateStyle.
				Foreground(Danger)

	TodayDateStyle = DueDateStyle.
			Foreground(Warning)

	// Priority indicators
	HighPriorityStyle = lipgloss.NewStyle().
				Foreground(PriorityHigh).
				Bold(true)

	MediumPriorityStyle = lipgloss.NewStyle().
				Foreground(PriorityMedium)

	LowPriorityStyle = lipgloss.NewStyle().
				Foreground(PriorityLow)

	// Section header
	SectionHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(Text).
				BorderStyle(lipgloss.NormalBorder()).
				BorderBottom(true).
				BorderForeground(lipgloss.Color("#D1D5DB")).
				Padding(0, 0, 0, 0).
				MarginBottom(1)

	// Status bar / help
	StatusBarStyle = lipgloss.NewStyle().
			Foreground(TextDim).
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			BorderForeground(lipgloss.Color("#D1D5DB")).
			Padding(0, 1)

	HelpKeyStyle = lipgloss.NewStyle().
			Foreground(Primary).
			Bold(true)

	HelpDescStyle = lipgloss.NewStyle().
			Foreground(TextDim)

	// Forms
	FormLabelStyle = lipgloss.NewStyle().
			Foreground(Text).
			Bold(true)

	FormInputStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#D1D5DB")).
			Padding(0, 1)

	FormFocusedInputStyle = FormInputStyle.
				BorderForeground(Primary)

	// GitHub items
	GitHubItemStyle = lipgloss.NewStyle().
			Padding(0, 1)

	GitHubRepoStyle = lipgloss.NewStyle().
			Foreground(Secondary)

	GitHubPRStyle = lipgloss.NewStyle().
			Foreground(Success)

	GitHubIssueStyle = lipgloss.NewStyle().
				Foreground(Warning)

	// Toggl items
	TogglProjectStyle = lipgloss.NewStyle().
				Foreground(Secondary).
				Bold(true)

	TogglDurationStyle = lipgloss.NewStyle().
				Foreground(Success)

	TogglDescStyle = lipgloss.NewStyle().
			Foreground(Text)

	// Error messages
	ErrorStyle = lipgloss.NewStyle().
			Foreground(Danger).
			Bold(true).
			Padding(0, 1)

	// Success messages
	SuccessStyle = lipgloss.NewStyle().
			Foreground(Success).
			Bold(true).
			Padding(0, 1)

	// Dialog/Modal
	DialogStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(Primary).
			Padding(1, 2).
			Background(BackgroundAlt)

	DialogTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(Text).
				MarginBottom(1)

	// Checkbox
	CheckboxUnchecked = lipgloss.NewStyle().
				Foreground(Muted)

	CheckboxChecked = lipgloss.NewStyle().
			Foreground(Success)

	// ASCII chart bars
	ChartBarStyle = lipgloss.NewStyle().
			Foreground(Primary)

	ChartLabelStyle = lipgloss.NewStyle().
			Foreground(TextDim)

	// Empty state
	EmptyStateStyle = lipgloss.NewStyle().
			Foreground(TextDim).
			Italic(true).
			Padding(2, 0)
)

// Helper functions

// GetPriorityStyle returns the appropriate style for a priority level
func GetPriorityStyle(priority string) lipgloss.Style {
	switch priority {
	case "high":
		return HighPriorityStyle
	case "medium":
		return MediumPriorityStyle
	case "low":
		return LowPriorityStyle
	default:
		return lipgloss.NewStyle().Foreground(Muted)
	}
}

// GetPriorityIndicator returns a visual indicator for priority
func GetPriorityIndicator(priority string) string {
	switch priority {
	case "high":
		return HighPriorityStyle.Render("!!!")
	case "medium":
		return MediumPriorityStyle.Render("!!")
	case "low":
		return LowPriorityStyle.Render("!")
	default:
		return ""
	}
}

// GetStatusStyle returns the appropriate style for a status
func GetStatusStyle(status string) lipgloss.Style {
	switch status {
	case "inbox":
		return lipgloss.NewStyle().Foreground(StatusInbox)
	case "active":
		return lipgloss.NewStyle().Foreground(StatusActive)
	case "scheduled":
		return lipgloss.NewStyle().Foreground(StatusScheduled)
	case "completed":
		return lipgloss.NewStyle().Foreground(StatusCompleted)
	case "cancelled":
		return lipgloss.NewStyle().Foreground(StatusCancelled)
	default:
		return lipgloss.NewStyle().Foreground(Muted)
	}
}

// RenderCheckbox renders a checkbox with the appropriate style
func RenderCheckbox(checked bool) string {
	if checked {
		return CheckboxChecked.Render("[x]")
	}
	return CheckboxUnchecked.Render("[ ]")
}
