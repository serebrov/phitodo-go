package tui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sebherzinger/phitodo-tui/internal/api"
	"github.com/sebherzinger/phitodo-tui/internal/config"
	"github.com/sebherzinger/phitodo-tui/internal/domain"
	"github.com/sebherzinger/phitodo-tui/internal/repository"
	"github.com/sebherzinger/phitodo-tui/internal/tui/components"
	"github.com/sebherzinger/phitodo-tui/internal/tui/styles"
	"github.com/sebherzinger/phitodo-tui/internal/tui/views"
)

// ViewType represents the current view
type ViewType int

const (
	ViewInbox ViewType = iota
	ViewToday
	ViewUpcoming
	ViewAnytime
	ViewCompleted
	ViewReview
	ViewGitHub
	ViewToggl
	ViewSettings
)

// AppMode represents the current mode
type AppMode int

const (
	ModeNormal AppMode = iota
	ModeCreateTask
	ModeEditTask
	ModeHelp
	ModeSearch
)

// KeyMap defines global keyboard shortcuts
type KeyMap struct {
	Quit        key.Binding
	Help        key.Binding
	AddTask     key.Binding
	EditTask    key.Binding
	DeleteTask  key.Binding
	ToggleTask  key.Binding
	ViewDetails key.Binding
	Refresh     key.Binding
	Search      key.Binding
	ViewInbox   key.Binding
	ViewToday   key.Binding
	ViewUpcoming key.Binding
	ViewAnytime  key.Binding
	ViewCompleted key.Binding
	ViewReview   key.Binding
	ViewGitHub   key.Binding
	ViewToggl    key.Binding
	ViewSettings key.Binding
}

// DefaultKeyMap returns the default key bindings
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		AddTask: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "add task"),
		),
		EditTask: key.NewBinding(
			key.WithKeys("e"),
			key.WithHelp("e", "edit task"),
		),
		DeleteTask: key.NewBinding(
			key.WithKeys("d", "backspace"),
			key.WithHelp("d", "delete task"),
		),
		ToggleTask: key.NewBinding(
			key.WithKeys(" ", "x"),
			key.WithHelp("space/x", "toggle complete"),
		),
		ViewDetails: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "view details"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "refresh"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search"),
		),
		ViewInbox: key.NewBinding(
			key.WithKeys("1"),
			key.WithHelp("1", "inbox"),
		),
		ViewToday: key.NewBinding(
			key.WithKeys("2"),
			key.WithHelp("2", "today"),
		),
		ViewUpcoming: key.NewBinding(
			key.WithKeys("3"),
			key.WithHelp("3", "upcoming"),
		),
		ViewAnytime: key.NewBinding(
			key.WithKeys("4"),
			key.WithHelp("4", "anytime"),
		),
		ViewCompleted: key.NewBinding(
			key.WithKeys("5"),
			key.WithHelp("5", "completed"),
		),
		ViewReview: key.NewBinding(
			key.WithKeys("6"),
			key.WithHelp("6", "review"),
		),
		ViewGitHub: key.NewBinding(
			key.WithKeys("7"),
			key.WithHelp("7", "github"),
		),
		ViewToggl: key.NewBinding(
			key.WithKeys("8"),
			key.WithHelp("8", "toggl"),
		),
		ViewSettings: key.NewBinding(
			key.WithKeys("0"),
			key.WithHelp("0", "settings"),
		),
	}
}

// Model is the main application model
type Model struct {
	// Core
	Config *config.Config
	Repo   *repository.Repository
	KeyMap KeyMap

	// Data
	Tasks    []domain.Task
	Projects []domain.Project
	Tags     []domain.Tag

	// API clients
	GitHubClient *api.GitHubClient
	TogglClient  *api.TogglClient

	// Views
	CurrentView   ViewType
	InboxView     *views.InboxView
	TodayView     *views.TodayView
	UpcomingView  *views.UpcomingView
	AnytimeView   *views.AnytimeView
	CompletedView *views.CompletedView
	ReviewView    *views.ReviewView
	GitHubView    *views.GitHubView
	TogglView     *views.TogglView
	SettingsView  *views.SettingsView

	// Mode & Forms
	Mode     AppMode
	TaskForm components.TaskFormModel
	Search   components.SearchModel

	// UI state
	Width   int
	Height  int
	Message string
	IsError bool
}

// NewModel creates a new application model
func NewModel(cfg *config.Config, repo *repository.Repository) *Model {
	githubClient := api.NewGitHubClient(cfg.GitHub.Token)
	togglClient := api.NewTogglClient(cfg.Toggl.Token)

	m := &Model{
		Config:       cfg,
		Repo:         repo,
		KeyMap:       DefaultKeyMap(),
		GitHubClient: githubClient,
		TogglClient:  togglClient,
		CurrentView:  ViewInbox,
		Mode:         ModeNormal,

		// Initialize views
		InboxView:     views.NewInboxView(),
		TodayView:     views.NewTodayView(),
		UpcomingView:  views.NewUpcomingView(),
		AnytimeView:   views.NewAnytimeView(),
		CompletedView: views.NewCompletedView(),
		ReviewView:    views.NewReviewView(),
		GitHubView:    views.NewGitHubView(githubClient),
		TogglView:     views.NewTogglView(togglClient),
		SettingsView:  views.NewSettingsView(cfg),
		Search:        components.NewSearch(),
	}

	return m
}

// Init implements tea.Model
func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadData(),
		tea.EnterAltScreen,
	)
}

func (m *Model) loadData() tea.Cmd {
	return func() tea.Msg {
		tasks, _ := m.Repo.GetAllTasks()
		projects, _ := m.Repo.GetAllProjects()
		tags, _ := m.Repo.GetAllTags()

		return dataLoadedMsg{
			Tasks:    tasks,
			Projects: projects,
			Tags:     tags,
		}
	}
}

type dataLoadedMsg struct {
	Tasks    []domain.Task
	Projects []domain.Project
	Tags     []domain.Tag
}

// Update implements tea.Model
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.updateViewSizes()
		return m, nil

	case dataLoadedMsg:
		m.Tasks = msg.Tasks
		m.Projects = msg.Projects
		m.Tags = msg.Tags
		m.updateViews()
		return m, nil

	case components.TaskFormResult:
		m.Mode = ModeNormal
		if msg.Submitted {
			if err := m.Repo.SaveTask(&msg.Task); err != nil {
				m.Message = "Error saving task: " + err.Error()
				m.IsError = true
			} else {
				m.Message = "Task saved"
				m.IsError = false
			}
			return m, m.loadData()
		}
		return m, nil

	case views.GitHubFetchResult:
		m.GitHubView.Update(msg)
		return m, nil

	case views.TogglFetchResult:
		m.TogglView.Update(msg)
		return m, nil

	case views.SettingsSavedMsg:
		m.SettingsView.Update(msg)
		// Update API clients with new tokens
		m.GitHubClient.SetToken(m.Config.GitHub.Token)
		m.TogglClient.SetToken(m.Config.Toggl.Token)
		return m, nil

	case views.GitHubImportMsg:
		// Import GitHub items as tasks
		importedCount := 0
		for _, task := range msg.Tasks {
			if err := m.Repo.SaveTask(&task); err != nil {
				m.Message = "Error importing: " + err.Error()
				m.IsError = true
				return m, nil
			}
			importedCount++
		}
		m.Message = fmt.Sprintf("Imported %d task(s) from GitHub", importedCount)
		m.IsError = false
		return m, m.loadData()

	case components.SearchCancelledMsg:
		m.Mode = ModeNormal
		return m, nil

	case components.SearchResultMsg:
		m.Mode = ModeNormal
		// Could navigate to selected task here
		return m, nil

	case tea.KeyMsg:
		// Clear message on any key
		m.Message = ""

		// Handle mode-specific input
		switch m.Mode {
		case ModeHelp:
			if msg.String() == "?" || msg.String() == "esc" || msg.String() == "q" {
				m.Mode = ModeNormal
			}
			return m, nil

		case ModeCreateTask, ModeEditTask:
			var cmd tea.Cmd
			m.TaskForm, cmd = m.TaskForm.Update(msg)
			return m, cmd

		case ModeSearch:
			var cmd tea.Cmd
			m.Search, cmd = m.Search.Update(msg)
			return m, cmd
		}

		// Global shortcuts
		switch {
		case key.Matches(msg, m.KeyMap.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.KeyMap.Help):
			m.Mode = ModeHelp
			return m, nil

		case key.Matches(msg, m.KeyMap.ViewInbox):
			m.CurrentView = ViewInbox
			return m, nil
		case key.Matches(msg, m.KeyMap.ViewToday):
			m.CurrentView = ViewToday
			return m, nil
		case key.Matches(msg, m.KeyMap.ViewUpcoming):
			m.CurrentView = ViewUpcoming
			return m, nil
		case key.Matches(msg, m.KeyMap.ViewAnytime):
			m.CurrentView = ViewAnytime
			return m, nil
		case key.Matches(msg, m.KeyMap.ViewCompleted):
			m.CurrentView = ViewCompleted
			return m, nil
		case key.Matches(msg, m.KeyMap.ViewReview):
			m.CurrentView = ViewReview
			return m, nil
		case key.Matches(msg, m.KeyMap.ViewGitHub):
			m.CurrentView = ViewGitHub
			if len(m.GitHubView.AssignedIssues) == 0 && m.Config.GitHub.Token != "" {
				m.GitHubView.Loading = true
				cmds = append(cmds, m.GitHubView.Fetch())
			}
			return m, tea.Batch(cmds...)
		case key.Matches(msg, m.KeyMap.ViewToggl):
			m.CurrentView = ViewToggl
			if len(m.TogglView.Entries) == 0 && m.Config.Toggl.Token != "" {
				m.TogglView.Loading = true
				cmds = append(cmds, m.TogglView.Fetch())
			}
			return m, tea.Batch(cmds...)
		case key.Matches(msg, m.KeyMap.ViewSettings):
			m.CurrentView = ViewSettings
			return m, nil

		case key.Matches(msg, m.KeyMap.Search):
			if m.isTaskView() {
				m.Mode = ModeSearch
				m.Search.SetTasks(m.Tasks)
				m.Search.Open()
				m.Search.SetSize(m.Width-10, m.Height-10)
			}
			return m, nil

		case key.Matches(msg, m.KeyMap.AddTask):
			if m.isTaskView() {
				m.Mode = ModeCreateTask
				m.TaskForm = components.NewTaskForm(components.TaskFormModeCreate, nil)
				m.TaskForm.SetSize(m.Width-10, m.Height-10)
			}
			return m, nil

		case key.Matches(msg, m.KeyMap.EditTask):
			if m.isTaskView() {
				if task := m.getSelectedTask(); task != nil {
					m.Mode = ModeEditTask
					m.TaskForm = components.NewTaskForm(components.TaskFormModeEdit, task)
					m.TaskForm.SetSize(m.Width-10, m.Height-10)
				}
			}
			return m, nil

		case key.Matches(msg, m.KeyMap.DeleteTask):
			if m.isTaskView() {
				if task := m.getSelectedTask(); task != nil {
					if err := m.Repo.DeleteTask(task.ID); err != nil {
						m.Message = "Error deleting task: " + err.Error()
						m.IsError = true
					} else {
						m.Message = "Task deleted"
						m.IsError = false
					}
					return m, m.loadData()
				}
				return m, nil
			}
			// Don't return here - let the key pass through to current view

		case key.Matches(msg, m.KeyMap.ToggleTask):
			if m.isTaskView() {
				if task := m.getSelectedTask(); task != nil {
					domain.ToggleTaskCompleted(task)
					if err := m.Repo.SaveTask(task); err != nil {
						m.Message = "Error updating task: " + err.Error()
						m.IsError = true
					}
					return m, m.loadData()
				}
			}
			return m, nil

		case key.Matches(msg, m.KeyMap.ViewDetails):
			// Open URL in browser for GitHub items
			if m.CurrentView == ViewGitHub {
				if item := m.GitHubView.SelectedItem(); item != nil {
					openURL(item.HTMLURL)
				}
			}
			return m, nil
		}

		// Pass to current view for navigation
		cmd := m.updateCurrentView(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) updateCurrentView(msg tea.Msg) tea.Cmd {
	switch m.CurrentView {
	case ViewInbox:
		var cmd tea.Cmd
		m.InboxView.TaskList, cmd = m.InboxView.TaskList.Update(msg)
		return cmd
	case ViewToday:
		var cmd tea.Cmd
		m.TodayView.TaskList, cmd = m.TodayView.TaskList.Update(msg)
		return cmd
	case ViewUpcoming:
		var cmd tea.Cmd
		m.UpcomingView.TaskList, cmd = m.UpcomingView.TaskList.Update(msg)
		return cmd
	case ViewAnytime:
		var cmd tea.Cmd
		m.AnytimeView.TaskList, cmd = m.AnytimeView.TaskList.Update(msg)
		return cmd
	case ViewCompleted:
		var cmd tea.Cmd
		m.CompletedView.TaskList, cmd = m.CompletedView.TaskList.Update(msg)
		return cmd
	case ViewReview:
		return m.ReviewView.Update(msg)
	case ViewGitHub:
		return m.GitHubView.Update(msg)
	case ViewToggl:
		return m.TogglView.Update(msg)
	case ViewSettings:
		return m.SettingsView.Update(msg)
	}
	return nil
}

func (m *Model) updateViewSizes() {
	contentHeight := m.Height - 6 // Header + tabs + status bar
	contentWidth := m.Width - 4

	m.InboxView.SetSize(contentWidth, contentHeight)
	m.TodayView.SetSize(contentWidth, contentHeight)
	m.UpcomingView.SetSize(contentWidth, contentHeight)
	m.AnytimeView.SetSize(contentWidth, contentHeight)
	m.CompletedView.SetSize(contentWidth, contentHeight)
	m.ReviewView.SetSize(contentWidth, contentHeight)
	m.GitHubView.SetSize(contentWidth, contentHeight)
	m.TogglView.SetSize(contentWidth, contentHeight)
	m.SettingsView.SetSize(contentWidth, contentHeight)
}

func (m *Model) updateViews() {
	m.InboxView.UpdateTasks(m.Tasks)
	m.TodayView.UpdateTasks(m.Tasks)
	m.UpcomingView.UpdateTasks(m.Tasks)
	m.AnytimeView.UpdateTasks(m.Tasks)
	m.CompletedView.UpdateTasks(m.Tasks)
	m.ReviewView.UpdateData(m.Tasks, m.Projects)
}

func (m *Model) isTaskView() bool {
	switch m.CurrentView {
	case ViewInbox, ViewToday, ViewUpcoming, ViewAnytime, ViewCompleted, ViewReview:
		return true
	}
	return false
}

func (m *Model) getSelectedTask() *domain.Task {
	switch m.CurrentView {
	case ViewInbox:
		return m.InboxView.SelectedTask()
	case ViewToday:
		return m.TodayView.SelectedTask()
	case ViewUpcoming:
		return m.UpcomingView.SelectedTask()
	case ViewAnytime:
		return m.AnytimeView.SelectedTask()
	case ViewCompleted:
		return m.CompletedView.SelectedTask()
	case ViewReview:
		return m.ReviewView.SelectedTask()
	}
	return nil
}

// View implements tea.Model
func (m *Model) View() string {
	if m.Width == 0 {
		return "Loading..."
	}

	var b strings.Builder

	// Header
	b.WriteString(m.renderHeader())
	b.WriteString("\n")

	// Tab bar
	b.WriteString(m.renderTabs())
	b.WriteString("\n")

	// Content (with overlay for forms/help)
	switch m.Mode {
	case ModeHelp:
		b.WriteString(m.renderHelp())
	case ModeCreateTask, ModeEditTask:
		b.WriteString(m.TaskForm.View())
	case ModeSearch:
		b.WriteString(m.Search.View())
	default:
		b.WriteString(m.renderContent())
	}

	// Status bar
	b.WriteString("\n")
	b.WriteString(m.renderStatusBar())

	return styles.AppStyle.Render(b.String())
}

func (m *Model) renderHeader() string {
	title := styles.HeaderStyle.Render("phitodo")

	helpKey := styles.HelpKeyStyle.Render("[?]")
	helpDesc := styles.HelpDescStyle.Render(" Help")

	quitKey := styles.HelpKeyStyle.Render("[q]")
	quitDesc := styles.HelpDescStyle.Render(" Quit")

	right := helpKey + helpDesc + "  " + quitKey + quitDesc

	gap := m.Width - lipgloss.Width(title) - lipgloss.Width(right) - 4
	if gap < 0 {
		gap = 0
	}

	return title + strings.Repeat(" ", gap) + right
}

func (m *Model) renderTabs() string {
	tabs := []struct {
		key  string
		name string
		view ViewType
	}{
		{"1", "Inbox", ViewInbox},
		{"2", "Today", ViewToday},
		{"3", "Upcoming", ViewUpcoming},
		{"4", "Anytime", ViewAnytime},
		{"5", "Done", ViewCompleted},
		{"6", "Review", ViewReview},
		{"7", "GitHub", ViewGitHub},
		{"8", "Toggl", ViewToggl},
		{"0", "Settings", ViewSettings},
	}

	var parts []string
	for _, tab := range tabs {
		label := fmt.Sprintf("[%s]%s", tab.key, tab.name)
		style := styles.InactiveTabStyle
		if tab.view == m.CurrentView {
			style = styles.ActiveTabStyle
		}
		parts = append(parts, style.Render(label))
	}

	return styles.TabBarStyle.Render(strings.Join(parts, " "))
}

func (m *Model) renderContent() string {
	switch m.CurrentView {
	case ViewInbox:
		return m.InboxView.TaskList.View()
	case ViewToday:
		return m.TodayView.TaskList.View()
	case ViewUpcoming:
		return m.UpcomingView.TaskList.View()
	case ViewAnytime:
		return m.AnytimeView.TaskList.View()
	case ViewCompleted:
		return m.CompletedView.TaskList.View()
	case ViewReview:
		return m.ReviewView.View()
	case ViewGitHub:
		return m.GitHubView.View()
	case ViewToggl:
		return m.TogglView.View()
	case ViewSettings:
		return m.SettingsView.View()
	}
	return ""
}

func (m *Model) renderStatusBar() string {
	var left string
	if m.Message != "" {
		if m.IsError {
			left = styles.ErrorStyle.Render(m.Message)
		} else {
			left = styles.SuccessStyle.Render(m.Message)
		}
	} else {
		// Show context-sensitive help
		if m.isTaskView() {
			left = m.InboxView.TaskList.HelpView()
		} else {
			left = styles.HelpDescStyle.Render("Navigate with j/k or arrows")
		}
	}

	// Show add shortcut for task views
	right := ""
	if m.isTaskView() {
		right = styles.HelpKeyStyle.Render("[a]") + styles.HelpDescStyle.Render("dd")
	}

	gap := m.Width - lipgloss.Width(left) - lipgloss.Width(right) - 6
	if gap < 0 {
		gap = 0
	}

	return styles.StatusBarStyle.Width(m.Width - 2).Render(left + strings.Repeat(" ", gap) + right)
}

func (m *Model) renderHelp() string {
	var b strings.Builder

	b.WriteString(styles.DialogTitleStyle.Render("Keyboard Shortcuts"))
	b.WriteString("\n\n")

	sections := []struct {
		title    string
		bindings []struct{ key, desc string }
	}{
		{
			"Navigation",
			[]struct{ key, desc string }{
				{"1-7, 0", "Switch views"},
				{"j/k, ↑/↓", "Move cursor"},
				{"Enter", "View details / Open URL"},
				{"?", "Show/hide help"},
				{"q", "Quit"},
			},
		},
		{
			"Task Management",
			[]struct{ key, desc string }{
				{"a", "Add new task"},
				{"e", "Edit selected task"},
				{"d", "Delete selected task"},
				{"Space/x", "Toggle task completion"},
			},
		},
		{
			"Task Form",
			[]struct{ key, desc string }{
				{"Tab", "Next field"},
				{"Shift+Tab", "Previous field"},
				{"Ctrl+S", "Save"},
				{"Esc", "Cancel"},
			},
		},
		{
			"GitHub / Toggl",
			[]struct{ key, desc string }{
				{"Tab", "Switch sections"},
				{"r", "Refresh data"},
				{"s", "Generate standup (Toggl)"},
			},
		},
	}

	for _, section := range sections {
		b.WriteString(styles.FormLabelStyle.Render(section.title))
		b.WriteString("\n")
		for _, binding := range section.bindings {
			b.WriteString(fmt.Sprintf("  %s  %s\n",
				styles.HelpKeyStyle.Render(fmt.Sprintf("%-15s", binding.key)),
				styles.HelpDescStyle.Render(binding.desc),
			))
		}
		b.WriteString("\n")
	}

	b.WriteString(styles.HelpDescStyle.Render("Press ? or Esc to close"))

	return styles.DialogStyle.Render(b.String())
}

// openURL opens a URL in the default browser
func openURL(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		return fmt.Errorf("unsupported platform")
	}

	return cmd.Start()
}
