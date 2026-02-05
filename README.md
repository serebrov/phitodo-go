# Phitodo TUI

A terminal-based task manager with GitHub and Toggl integration.

## Features

- Task management with status (inbox/active/scheduled/completed/cancelled), priority, kind, and size
- Multiple views: Inbox, Today, Upcoming, Anytime, Completed, Review
- GitHub integration: assigned issues, review-requested PRs, open PRs
- Toggl integration: time entries, standup report generator
- SQLite database for local storage
- Import/export functionality

## Installation

```bash
go install github.com/sebherzinger/phitodo-tui/cmd/phitodo@latest
```

Or build from source:

```bash
git clone https://github.com/sebherzinger/phitodo-tui.git
cd phitodo-tui
go build -o phitodo ./cmd/phitodo
```

## Usage

```bash
# Start the TUI
phitodo

# Export data
phitodo export [output.json]

# Import from phitodo export
phitodo import backup.json

# Import from web app backup
phitodo import-web phitodo-backup.json
```

## Keyboard Shortcuts

### Global

| Key | Action |
|-----|--------|
| `1-8, 0` | Switch views |
| `j/k` or `↑/↓` | Navigate |
| `q` | Quit |
| `?` | Help |

### Task Management

| Key | Action |
|-----|--------|
| `a` | Add new task |
| `e` | Edit selected task |
| `d` | Delete selected task |
| `Space` or `x` | Toggle task completion |
| `/` | Search tasks |
| `Enter` | View details / Open URL |

### Task Form

| Key | Action |
|-----|--------|
| `Tab` | Next field |
| `Shift+Tab` | Previous field |
| `Ctrl+S` | Save |
| `Esc` | Cancel |

### Due Date Input

Smart date parsing supports:
- `today`, `tomorrow`, `next week`
- Day names: `monday`, `tuesday`, etc.
- `next monday`, `next friday`, etc.
- Dates: `2024-01-15`, `Jan 15`, `January 15`

## Views

1. **Inbox** - Tasks without a scheduled date
2. **Today** - Tasks due today or overdue
3. **Upcoming** - Tasks scheduled for the future
4. **Anytime** - Active tasks without due dates
5. **Completed** - Finished tasks
6. **Review** - Overdue tasks and stale projects
7. **GitHub** - Issues and PRs from GitHub
8. **Toggl** - Time tracking entries
0. **Settings** - Configure API tokens

## Configuration

Settings are stored in `~/.phitodo/config.toml`:

```toml
[github]
token = "ghp_..."
allowed_repos = ["owner/repo1", "owner/repo2"]

[toggl]
token = "..."
hidden_project_names = ["Personal"]

[ui]
show_completed_count = 50
vim_mode = true
```

## Data Storage

All data is stored in `~/.phitodo/`:
- `data.db` - SQLite database
- `config.toml` - Configuration file

## License

MIT
