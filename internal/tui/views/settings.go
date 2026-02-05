package views

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/sebherzinger/phitodo-tui/internal/config"
	"github.com/sebherzinger/phitodo-tui/internal/tui/styles"
)

// SettingsField represents which field is focused
type SettingsField int

const (
	SettingsFieldGitHubToken SettingsField = iota
	SettingsFieldTogglToken
	SettingsFieldSave
)

// SettingsSavedMsg is sent when settings are saved
type SettingsSavedMsg struct {
	Error error
}

// SettingsView displays application settings
type SettingsView struct {
	Config           *config.Config
	GitHubTokenInput textinput.Model
	TogglTokenInput  textinput.Model
	FocusedField     SettingsField
	Width            int
	Height           int
	Message          string
	IsError          bool
}

// NewSettingsView creates a new settings view
func NewSettingsView(cfg *config.Config) *SettingsView {
	githubInput := textinput.New()
	githubInput.Placeholder = "GitHub Personal Access Token"
	githubInput.EchoMode = textinput.EchoNormal
	githubInput.Width = 50
	githubInput.Focus()

	togglInput := textinput.New()
	togglInput.Placeholder = "Toggl API Token"
	togglInput.EchoMode = textinput.EchoNormal
	togglInput.Width = 50

	v := &SettingsView{
		Config:           cfg,
		GitHubTokenInput: githubInput,
		TogglTokenInput:  togglInput,
		FocusedField:     SettingsFieldGitHubToken,
	}

	// Pre-fill existing values
	if cfg.GitHub.Token != "" {
		v.GitHubTokenInput.SetValue(cfg.GitHub.Token)
	}
	if cfg.Toggl.Token != "" {
		v.TogglTokenInput.SetValue(cfg.Toggl.Token)
	}

	return v
}

// SetSize sets the view dimensions
func (v *SettingsView) SetSize(width, height int) {
	v.Width = width
	v.Height = height
	v.GitHubTokenInput.Width = width - 20
	v.TogglTokenInput.Width = width - 20
}

// Update handles messages
func (v *SettingsView) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case SettingsSavedMsg:
		if msg.Error != nil {
			v.Message = "Error saving settings: " + msg.Error.Error()
			v.IsError = true
		} else {
			v.Message = "Settings saved successfully"
			v.IsError = false
		}
		return nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("tab", "down"))):
			v.nextField()
			return nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("shift+tab", "up"))):
			v.prevField()
			return nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if v.FocusedField == SettingsFieldSave {
				return v.save()
			}
			v.nextField()
			return nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+s"))):
			return v.save()
		}
	}

	// Update focused input
	switch v.FocusedField {
	case SettingsFieldGitHubToken:
		v.GitHubTokenInput, cmd = v.GitHubTokenInput.Update(msg)
	case SettingsFieldTogglToken:
		v.TogglTokenInput, cmd = v.TogglTokenInput.Update(msg)
	}

	return cmd
}

func (v *SettingsView) nextField() {
	v.blurCurrent()
	v.FocusedField = (v.FocusedField + 1) % (SettingsFieldSave + 1)
	v.focusCurrent()
}

func (v *SettingsView) prevField() {
	v.blurCurrent()
	if v.FocusedField == 0 {
		v.FocusedField = SettingsFieldSave
	} else {
		v.FocusedField--
	}
	v.focusCurrent()
}

func (v *SettingsView) blurCurrent() {
	switch v.FocusedField {
	case SettingsFieldGitHubToken:
		v.GitHubTokenInput.Blur()
	case SettingsFieldTogglToken:
		v.TogglTokenInput.Blur()
	}
}

func (v *SettingsView) focusCurrent() {
	switch v.FocusedField {
	case SettingsFieldGitHubToken:
		v.GitHubTokenInput.Focus()
	case SettingsFieldTogglToken:
		v.TogglTokenInput.Focus()
	}
}

func (v *SettingsView) save() tea.Cmd {
	v.Config.GitHub.Token = v.GitHubTokenInput.Value()
	v.Config.Toggl.Token = v.TogglTokenInput.Value()

	return func() tea.Msg {
		err := config.SaveConfig(v.Config)
		return SettingsSavedMsg{Error: err}
	}
}

// GetConfig returns the current config
func (v *SettingsView) GetConfig() *config.Config {
	return v.Config
}

// View renders the view
func (v *SettingsView) View() string {
	var b strings.Builder

	b.WriteString(styles.SectionHeaderStyle.Render("Settings"))
	b.WriteString("\n\n")

	// GitHub Token
	b.WriteString(v.renderField("GitHub Token", v.GitHubTokenInput.View(), v.FocusedField == SettingsFieldGitHubToken))
	b.WriteString(styles.HelpDescStyle.Render("  Required for GitHub integration. Create at github.com/settings/tokens"))
	b.WriteString("\n\n")

	// Toggl Token
	b.WriteString(v.renderField("Toggl Token", v.TogglTokenInput.View(), v.FocusedField == SettingsFieldTogglToken))
	b.WriteString(styles.HelpDescStyle.Render("  Required for Toggl integration. Find at track.toggl.com/profile"))
	b.WriteString("\n\n")

	// Save button
	saveStyle := styles.HelpDescStyle
	if v.FocusedField == SettingsFieldSave {
		saveStyle = styles.HighPriorityStyle
	}
	b.WriteString(saveStyle.Render("[ Save Settings ]"))
	b.WriteString("\n\n")

	// Message
	if v.Message != "" {
		if v.IsError {
			b.WriteString(styles.ErrorStyle.Render(v.Message))
		} else {
			b.WriteString(styles.SuccessStyle.Render(v.Message))
		}
		b.WriteString("\n\n")
	}

	b.WriteString(styles.HelpDescStyle.Render("Tab: next field • Ctrl+S: save"))

	return b.String()
}

func (v *SettingsView) renderField(label, value string, focused bool) string {
	labelStyle := styles.FormLabelStyle
	if focused {
		labelStyle = labelStyle.Foreground(styles.Primary)
	}

	return labelStyle.Render(label+":") + "\n" + value + "\n"
}
