package views

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sebherzinger/phitodo-tui/internal/api"
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/tui/styles"
	"github.com/sebherzinger/phitodo-tui/internal/utils"
)

// TogglDateRange represents the date range selection
type TogglDateRange int

const (
	TogglRangeToday TogglDateRange = iota
	TogglRangeWeek
	TogglRangeLast7Days
)

// TogglFetchResult is the message returned after fetching
type TogglFetchResult struct {
	Entries []domain.TogglTimeEntry
	Error   error
}

// TogglView displays Toggl time entries
type TogglView struct {
	Client       *api.TogglClient
	Entries      []domain.TogglTimeEntry
	Groups       []domain.ProjectGroup
	Loading      bool
	Error        string
	DateRange    TogglDateRange
	Cursor       int
	Width        int
	Height       int
	ShowStandup  bool
	StandupText  string
}

// NewTogglView creates a new Toggl view
func NewTogglView(client *api.TogglClient) *TogglView {
	return &TogglView{
		Client:    client,
		DateRange: TogglRangeToday,
	}
}

// SetSize sets the view dimensions
func (v *TogglView) SetSize(width, height int) {
	v.Width = width
	v.Height = height
}

// Fetch fetches Toggl time entries
func (v *TogglView) Fetch() tea.Cmd {
	startDate, endDate := v.getDateRange()

	return func() tea.Msg {
		ctx := context.Background()
		entries, err := v.Client.FetchTimeEntries(ctx, startDate, endDate)
		return TogglFetchResult{
			Entries: entries,
			Error:   err,
		}
	}
}

func (v *TogglView) getDateRange() (string, string) {
	switch v.DateRange {
	case TogglRangeToday:
		return utils.GetStandupDateRange(1)
	case TogglRangeWeek:
		return utils.GetWeekStartEnd()
	case TogglRangeLast7Days:
		return utils.GetStandupDateRange(7)
	}
	return utils.GetStandupDateRange(1)
}

// Update handles messages
func (v *TogglView) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case TogglFetchResult:
		v.Loading = false
		if msg.Error != nil {
			v.Error = msg.Error.Error()
		} else {
			v.Error = ""
			v.Entries = msg.Entries
			v.Groups = utils.GroupEntriesByProject(msg.Entries)
		}
		return nil

	case tea.KeyMsg:
		if v.ShowStandup {
			// In standup view, esc closes it
			if key.Matches(msg, key.NewBinding(key.WithKeys("esc"))) {
				v.ShowStandup = false
			}
			return nil
		}

		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("1"))):
			v.DateRange = TogglRangeToday
			v.Loading = true
			return v.Fetch()
		case key.Matches(msg, key.NewBinding(key.WithKeys("2"))):
			v.DateRange = TogglRangeWeek
			v.Loading = true
			return v.Fetch()
		case key.Matches(msg, key.NewBinding(key.WithKeys("3"))):
			v.DateRange = TogglRangeLast7Days
			v.Loading = true
			return v.Fetch()
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
			v.moveUp()
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
			v.moveDown()
		case key.Matches(msg, key.NewBinding(key.WithKeys("r"))):
			v.Loading = true
			return v.Fetch()
		case key.Matches(msg, key.NewBinding(key.WithKeys("s"))):
			v.generateStandup()
		}
	}
	return nil
}

func (v *TogglView) moveUp() {
	if v.Cursor > 0 {
		v.Cursor--
	}
}

func (v *TogglView) moveDown() {
	maxCursor := len(v.Groups) - 1
	if v.Cursor < maxCursor {
		v.Cursor++
	}
}

func (v *TogglView) generateStandup() {
	startDate, endDate := v.getDateRange()
	days := 1
	if v.DateRange == TogglRangeLast7Days {
		days = 7
	} else if v.DateRange == TogglRangeWeek {
		days = 7
	}

	v.StandupText = utils.BuildStandupMarkdown(startDate, endDate, v.Groups, &utils.StandupOptions{Days: days})
	v.ShowStandup = true
}

// View renders the view
func (v *TogglView) View() string {
	if v.ShowStandup {
		return v.renderStandup()
	}

	var b strings.Builder

	b.WriteString(styles.SectionHeaderStyle.Render("Toggl Time Tracking"))
	b.WriteString("\n\n")

	if v.Loading {
		b.WriteString(styles.HelpDescStyle.Render("Loading..."))
		return b.String()
	}

	if v.Error != "" {
		b.WriteString(styles.ErrorStyle.Render("Error: " + v.Error))
		b.WriteString("\n\n")
	}

	// Date range tabs
	b.WriteString(v.renderDateTabs())
	b.WriteString("\n\n")

	// Total time
	totalSeconds := v.calculateTotal()
	b.WriteString(styles.TogglDurationStyle.Render(fmt.Sprintf("Total: %s", utils.FormatDuration(totalSeconds))))
	b.WriteString("\n\n")

	// Project groups
	if len(v.Groups) == 0 {
		b.WriteString(styles.EmptyStateStyle.Render("No time entries"))
	} else {
		b.WriteString(v.renderProjectGroups())
	}

	b.WriteString("\n")
	b.WriteString(styles.HelpDescStyle.Render("1/2/3: date range • s: standup report • r: refresh"))

	return b.String()
}

func (v *TogglView) renderDateTabs() string {
	tabs := []struct {
		label string
		rng   TogglDateRange
	}{
		{"[1] Today", TogglRangeToday},
		{"[2] This Week", TogglRangeWeek},
		{"[3] Last 7 Days", TogglRangeLast7Days},
	}

	var parts []string
	for _, tab := range tabs {
		style := styles.InactiveTabStyle
		if tab.rng == v.DateRange {
			style = styles.ActiveTabStyle
		}
		parts = append(parts, style.Render(tab.label))
	}

	return strings.Join(parts, "  ")
}

func (v *TogglView) calculateTotal() int {
	var total int
	for _, g := range v.Groups {
		total += g.TotalSeconds
	}
	return total
}

func (v *TogglView) renderProjectGroups() string {
	var b strings.Builder

	for i, group := range v.Groups {
		selected := i == v.Cursor

		// Project header
		indicator := " "
		if selected {
			indicator = styles.HighPriorityStyle.Render(">")
		}

		projectLine := fmt.Sprintf("%s %s  %s",
			indicator,
			styles.TogglProjectStyle.Render(group.ProjectName),
			styles.TogglDurationStyle.Render(utils.FormatDuration(group.TotalSeconds)),
		)

		if selected {
			projectLine = styles.SelectedTaskStyle.Render(projectLine)
		}
		b.WriteString(projectLine)
		b.WriteString("\n")

		// Title groups (only show if selected or all expanded)
		if selected {
			for _, tg := range group.TitleGroups {
				entryLine := fmt.Sprintf("    %s  %s",
					styles.TogglDescStyle.Render(tg.Title),
					styles.HelpDescStyle.Render(utils.FormatDuration(tg.TotalSeconds)),
				)
				b.WriteString(entryLine)
				b.WriteString("\n")
			}
		}
	}

	return b.String()
}

func (v *TogglView) renderStandup() string {
	var b strings.Builder

	b.WriteString(styles.DialogTitleStyle.Render("Standup Report"))
	b.WriteString("\n\n")
	b.WriteString(v.StandupText)
	b.WriteString("\n\n")
	b.WriteString(styles.HelpDescStyle.Render("Esc: close"))

	return styles.DialogStyle.Render(b.String())
}
