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
)

// GitHubFetchResult is the message returned after fetching
type GitHubFetchResult struct {
	AssignedIssues     []domain.GitHubIssue
	ReviewRequestedPRs []domain.GitHubIssue
	MyOpenPRs          []domain.GitHubIssue
	Error              error
}

// GitHubImportMsg is sent when user wants to import GitHub items as tasks
type GitHubImportMsg struct {
	Tasks []domain.Task
}

// GitHubView displays GitHub issues and PRs
type GitHubView struct {
	Client             *api.GitHubClient
	AssignedIssues     []domain.GitHubIssue
	ReviewRequestedPRs []domain.GitHubIssue
	MyOpenPRs          []domain.GitHubIssue
	Loading            bool
	Error              string
	Cursor             int
	Width              int
	Height             int
}

// NewGitHubView creates a new GitHub view
func NewGitHubView(client *api.GitHubClient) *GitHubView {
	return &GitHubView{
		Client: client,
	}
}

// SetSize sets the view dimensions
func (v *GitHubView) SetSize(width, height int) {
	v.Width = width
	v.Height = height
}

// Fetch fetches GitHub data
func (v *GitHubView) Fetch() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		result := GitHubFetchResult{}

		var err error
		result.AssignedIssues, err = v.Client.FetchAssignedIssues(ctx)
		if err != nil {
			result.Error = err
			return result
		}

		result.ReviewRequestedPRs, err = v.Client.FetchReviewRequestedPRs(ctx)
		if err != nil {
			result.Error = err
			return result
		}

		result.MyOpenPRs, err = v.Client.FetchMyOpenPRs(ctx)
		if err != nil {
			result.Error = err
			return result
		}

		return result
	}
}

// flatItem represents an item in the flattened list with its type
type flatItem struct {
	Issue    domain.GitHubIssue
	IsReview bool // true if this is a review request
}

// getFlatList returns all items as a flat list for navigation
func (v *GitHubView) getFlatList() []flatItem {
	var items []flatItem

	for _, issue := range v.AssignedIssues {
		items = append(items, flatItem{Issue: issue, IsReview: false})
	}
	for _, pr := range v.ReviewRequestedPRs {
		items = append(items, flatItem{Issue: pr, IsReview: true})
	}
	for _, pr := range v.MyOpenPRs {
		items = append(items, flatItem{Issue: pr, IsReview: false})
	}

	return items
}

// Update handles messages
func (v *GitHubView) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case GitHubFetchResult:
		v.Loading = false
		if msg.Error != nil {
			v.Error = msg.Error.Error()
		} else {
			v.Error = ""
			v.AssignedIssues = msg.AssignedIssues
			v.ReviewRequestedPRs = msg.ReviewRequestedPRs
			v.MyOpenPRs = msg.MyOpenPRs
		}
		return nil

	case tea.KeyMsg:
		totalItems := len(v.AssignedIssues) + len(v.ReviewRequestedPRs) + len(v.MyOpenPRs)

		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
			if v.Cursor > 0 {
				v.Cursor--
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
			if v.Cursor < totalItems-1 {
				v.Cursor++
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("r"))):
			v.Loading = true
			return v.Fetch()
		case key.Matches(msg, key.NewBinding(key.WithKeys("i"))):
			return v.importSelected()
		case key.Matches(msg, key.NewBinding(key.WithKeys("A"))):
			return v.importAll()
		}
	}
	return nil
}

func (v *GitHubView) importSelected() tea.Cmd {
	items := v.getFlatList()
	if v.Cursor < 0 || v.Cursor >= len(items) {
		return nil
	}

	item := items[v.Cursor]
	var task domain.Task
	if item.IsReview {
		task = domain.CreateTaskFromGitHubReview(item.Issue)
	} else {
		task = domain.CreateTaskFromGitHubIssue(item.Issue)
	}

	return func() tea.Msg {
		return GitHubImportMsg{Tasks: []domain.Task{task}}
	}
}

func (v *GitHubView) importAll() tea.Cmd {
	var tasks []domain.Task

	for _, issue := range v.AssignedIssues {
		tasks = append(tasks, domain.CreateTaskFromGitHubIssue(issue))
	}
	for _, pr := range v.ReviewRequestedPRs {
		tasks = append(tasks, domain.CreateTaskFromGitHubReview(pr))
	}
	for _, pr := range v.MyOpenPRs {
		tasks = append(tasks, domain.CreateTaskFromGitHubIssue(pr))
	}

	if len(tasks) == 0 {
		return nil
	}

	return func() tea.Msg {
		return GitHubImportMsg{Tasks: tasks}
	}
}

// SelectedItem returns the selected issue/PR
func (v *GitHubView) SelectedItem() *domain.GitHubIssue {
	items := v.getFlatList()
	if v.Cursor >= 0 && v.Cursor < len(items) {
		return &items[v.Cursor].Issue
	}
	return nil
}

// View renders the view
func (v *GitHubView) View() string {
	var b strings.Builder

	b.WriteString(styles.SectionHeaderStyle.Render("GitHub"))
	b.WriteString("\n\n")

	if v.Loading {
		b.WriteString(styles.HelpDescStyle.Render("Loading..."))
		return b.String()
	}

	if v.Error != "" {
		b.WriteString(styles.ErrorStyle.Render("Error: " + v.Error))
		b.WriteString("\n\n")
	}

	cursorIndex := 0

	// Assigned Issues section
	b.WriteString(styles.FormLabelStyle.Render(fmt.Sprintf("Assigned Issues (%d)", len(v.AssignedIssues))))
	b.WriteString("\n")
	if len(v.AssignedIssues) == 0 {
		b.WriteString(styles.HelpDescStyle.Render("  No assigned issues"))
		b.WriteString("\n")
	} else {
		for _, item := range v.AssignedIssues {
			b.WriteString(v.renderIssueItem(item, cursorIndex == v.Cursor, false))
			b.WriteString("\n")
			cursorIndex++
		}
	}
	b.WriteString("\n")

	// Review Requested section
	b.WriteString(styles.FormLabelStyle.Render(fmt.Sprintf("Review Requested (%d)", len(v.ReviewRequestedPRs))))
	b.WriteString("\n")
	if len(v.ReviewRequestedPRs) == 0 {
		b.WriteString(styles.HelpDescStyle.Render("  No review requests"))
		b.WriteString("\n")
	} else {
		for _, item := range v.ReviewRequestedPRs {
			b.WriteString(v.renderIssueItem(item, cursorIndex == v.Cursor, true))
			b.WriteString("\n")
			cursorIndex++
		}
	}
	b.WriteString("\n")

	// My PRs section
	b.WriteString(styles.FormLabelStyle.Render(fmt.Sprintf("My Open PRs (%d)", len(v.MyOpenPRs))))
	b.WriteString("\n")
	if len(v.MyOpenPRs) == 0 {
		b.WriteString(styles.HelpDescStyle.Render("  No open PRs"))
		b.WriteString("\n")
	} else {
		for _, item := range v.MyOpenPRs {
			b.WriteString(v.renderIssueItem(item, cursorIndex == v.Cursor, false))
			b.WriteString("\n")
			cursorIndex++
		}
	}

	b.WriteString("\n")
	b.WriteString(styles.HelpDescStyle.Render("r: refresh • i: import • A: import all • Enter: open in browser"))

	return b.String()
}

func (v *GitHubView) renderIssueItem(item domain.GitHubIssue, selected bool, isReview bool) string {
	var parts []string

	// Selection indicator
	if selected {
		parts = append(parts, styles.HighPriorityStyle.Render(">"))
	} else {
		parts = append(parts, " ")
	}

	// Type indicator
	if isReview {
		parts = append(parts, styles.HighPriorityStyle.Render("Review"))
	} else if item.IsPR {
		parts = append(parts, styles.GitHubPRStyle.Render("PR"))
	} else {
		parts = append(parts, styles.GitHubIssueStyle.Render("Issue"))
	}

	// Number
	parts = append(parts, styles.HelpDescStyle.Render(fmt.Sprintf("#%d", item.Number)))

	// Title
	maxWidth := v.Width - 50
	title := item.Title
	if len(title) > maxWidth && maxWidth > 0 {
		title = title[:maxWidth-3] + "..."
	}
	parts = append(parts, styles.TaskTitleStyle.Render(title))

	// Repo
	parts = append(parts, styles.GitHubRepoStyle.Render(item.RepoFullName))

	line := strings.Join(parts, " ")
	if selected {
		return styles.SelectedTaskStyle.Render(line)
	}
	return styles.GitHubItemStyle.Render(line)
}
