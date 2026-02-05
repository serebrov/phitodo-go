package utils

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/sebherzinger/phitodo-tui/internal/domain"
)

// FormatDuration formats seconds as a human-readable duration
func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "Running..."
	}

	hours := seconds / 3600
	minutes := (seconds % 3600) / 60

	if hours > 0 && minutes > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", minutes)
}

// FormatDurationShort formats seconds as compact duration (e.g., "2h30m")
func FormatDurationShort(seconds int) string {
	if seconds < 0 {
		return "Running"
	}

	hours := seconds / 3600
	minutes := (seconds % 3600) / 60

	if hours > 0 && minutes > 0 {
		return fmt.Sprintf("%dh%dm", hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", minutes)
}

// FormatSinceDate formats a date string for the standup header
func FormatSinceDate(dateStr string) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	return t.Format("Monday (2 January 2006)")
}

// GroupEntriesByProject groups time entries by project, then by title
func GroupEntriesByProject(entries []domain.TogglTimeEntry) []domain.ProjectGroup {
	// Group by project
	projectMap := make(map[string][]domain.TogglTimeEntry)
	for _, entry := range entries {
		projectName := entry.ProjectName
		if projectName == "" {
			projectName = "No project"
		}
		projectMap[projectName] = append(projectMap[projectName], entry)
	}

	// Convert to ProjectGroups and group by title within each project
	var groups []domain.ProjectGroup
	for projectName, projectEntries := range projectMap {
		titleGroups := groupByTitle(projectEntries)

		var totalSeconds int
		for _, tg := range titleGroups {
			totalSeconds += tg.TotalSeconds
		}

		groups = append(groups, domain.ProjectGroup{
			ProjectName:  projectName,
			TotalSeconds: totalSeconds,
			TitleGroups:  titleGroups,
		})
	}

	// Sort by latest entry time (most recent first)
	sort.Slice(groups, func(i, j int) bool {
		latestI := getLatestEntryTime(groups[i].TitleGroups)
		latestJ := getLatestEntryTime(groups[j].TitleGroups)
		return latestI.After(latestJ)
	})

	return groups
}

func groupByTitle(entries []domain.TogglTimeEntry) []domain.EntryGroup {
	titleMap := make(map[string][]domain.TogglTimeEntry)
	for _, entry := range entries {
		title := entry.Description
		if title == "" {
			title = "No description"
		}
		titleMap[title] = append(titleMap[title], entry)
	}

	var groups []domain.EntryGroup
	for title, titleEntries := range titleMap {
		var totalSeconds int
		for _, e := range titleEntries {
			if e.Duration >= 0 { // Exclude running timers
				totalSeconds += e.Duration
			}
		}

		groups = append(groups, domain.EntryGroup{
			Title:        title,
			Entries:      titleEntries,
			TotalSeconds: totalSeconds,
		})
	}

	// Sort by latest entry time
	sort.Slice(groups, func(i, j int) bool {
		latestI := getLatestEntryTimeFromEntries(groups[i].Entries)
		latestJ := getLatestEntryTimeFromEntries(groups[j].Entries)
		return latestI.After(latestJ)
	})

	return groups
}

func getLatestEntryTime(groups []domain.EntryGroup) time.Time {
	var latest time.Time
	for _, g := range groups {
		t := getLatestEntryTimeFromEntries(g.Entries)
		if t.After(latest) {
			latest = t
		}
	}
	return latest
}

func getLatestEntryTimeFromEntries(entries []domain.TogglTimeEntry) time.Time {
	var latest time.Time
	for _, e := range entries {
		if e.Start.After(latest) {
			latest = e.Start
		}
	}
	return latest
}

// StandupOptions contains options for standup report generation
type StandupOptions struct {
	Days int // Number of days covered (for week summary)
}

// BuildStandupMarkdown generates a markdown standup report
func BuildStandupMarkdown(startDate, endDate string, groups []domain.ProjectGroup, opts *StandupOptions) string {
	var sb strings.Builder

	// Header
	sb.WriteString("Since ")
	sb.WriteString(FormatSinceDate(startDate))
	sb.WriteString(":\n")

	// Projects and tasks
	for _, pg := range groups {
		sb.WriteString("* ")
		sb.WriteString(pg.ProjectName)
		sb.WriteString("\n")

		for _, tg := range pg.TitleGroups {
			sb.WriteString("    * ")
			sb.WriteString(tg.Title)
			sb.WriteString("\n")
		}
	}

	sb.WriteString("\n")
	sb.WriteString("Problems or bottlenecks: \n*\n")
	sb.WriteString("Next: \n*\n")

	// Week summary (if applicable)
	if opts != nil && opts.Days >= 7 {
		var totalSeconds int
		for _, pg := range groups {
			totalSeconds += pg.TotalSeconds
		}

		if totalSeconds > 0 {
			avgPerDay := totalSeconds / opts.Days
			sb.WriteString("\n")
			sb.WriteString(fmt.Sprintf("Week summary: %s total (~%s/day average)\n",
				FormatDuration(totalSeconds), FormatDuration(avgPerDay)))
		}
	}

	return sb.String()
}

// GetStandupDateRange returns the date range for a standup report
func GetStandupDateRange(days int) (start, end string) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	startTime := today.AddDate(0, 0, -days+1)

	return startTime.Format("2006-01-02"), today.Format("2006-01-02")
}

// ToLocalYYYYMMDD converts a time to local YYYY-MM-DD format
func ToLocalYYYYMMDD(t time.Time) string {
	return t.Local().Format("2006-01-02")
}

// FormatDayLabel formats a date as "Mon 01/26"
func FormatDayLabel(dateStr string) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	return t.Format("Mon 01/02")
}

// GetDaysInRange returns all dates in a range (inclusive)
func GetDaysInRange(startStr, endStr string) []string {
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		return nil
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		return nil
	}

	var days []string
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format("2006-01-02"))
	}
	return days
}

// GetWeekStartEnd returns the start and end of the current week (Mon-Sun)
func GetWeekStartEnd() (start, end string) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Find Monday
	weekday := int(today.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday
	}
	monday := today.AddDate(0, 0, -(weekday - 1))
	sunday := monday.AddDate(0, 0, 6)

	return monday.Format("2006-01-02"), sunday.Format("2006-01-02")
}

// FormatDueDateLabel returns a human-readable due date label
func FormatDueDateLabel(dueDate *time.Time) string {
	if dueDate == nil {
		return ""
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	due := time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), 0, 0, 0, 0, dueDate.Location())

	diff := due.Sub(today).Hours() / 24

	if diff < -1 {
		return "Overdue"
	} else if diff < 0 {
		return "Due yesterday"
	} else if diff < 1 {
		return "Due today"
	} else if diff < 2 {
		return "Due tomorrow"
	}

	return "Due " + dueDate.Format("Jan 2")
}

// FormatEntryStart formats entry start time for display
func FormatEntryStart(t time.Time) string {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	entryDay := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())

	if entryDay.Equal(today) {
		return t.Format("15:04")
	}
	return t.Format("Mon 2 15:04")
}
