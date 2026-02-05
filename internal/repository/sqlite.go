package repository

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/sebherzinger/phitodo-tui/internal/domain"
	_ "modernc.org/sqlite"
)

// Repository handles all database operations
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new repository with SQLite database
func NewRepository(dataDir string) (*Repository, error) {
	// Ensure data directory exists
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	dbPath := filepath.Join(dataDir, "data.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	repo := &Repository{db: db}
	if err := repo.migrate(); err != nil {
		db.Close()
		return nil, err
	}

	return repo, nil
}

// Close closes the database connection
func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS tasks (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		notes TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		due_date TEXT,
		start_date TEXT,
		completed_at TEXT,
		project_id TEXT,
		section_id TEXT,
		parent_task_id TEXT,
		priority TEXT NOT NULL DEFAULT 'none',
		tags TEXT NOT NULL DEFAULT '[]',
		status TEXT NOT NULL DEFAULT 'inbox',
		repeat_rule TEXT,
		reminders TEXT NOT NULL DEFAULT '[]',
		order_index INTEGER NOT NULL,
		deleted INTEGER NOT NULL DEFAULT 0,
		kind TEXT,
		size TEXT,
		assignee TEXT,
		context_url TEXT,
		metadata TEXT
	);

	CREATE TABLE IF NOT EXISTS projects (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		color TEXT,
		icon TEXT,
		order_index INTEGER NOT NULL,
		is_inbox INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		deleted INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS tags (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		color TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		deleted INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS sections (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL,
		name TEXT NOT NULL,
		order_index INTEGER NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		deleted INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (project_id) REFERENCES projects(id)
	);

	CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
	CREATE INDEX IF NOT EXISTS idx_tasks_project_id ON tasks(project_id);
	CREATE INDEX IF NOT EXISTS idx_tasks_due_date ON tasks(due_date);
	CREATE INDEX IF NOT EXISTS idx_sections_project_id ON sections(project_id);
	`

	_, err := r.db.Exec(schema)
	return err
}

// Task operations

// GetAllTasks returns all non-deleted tasks
func (r *Repository) GetAllTasks() ([]domain.Task, error) {
	rows, err := r.db.Query(`
		SELECT id, title, notes, created_at, updated_at, due_date, start_date,
		       completed_at, project_id, section_id, parent_task_id, priority,
		       tags, status, repeat_rule, reminders, order_index, deleted,
		       kind, size, assignee, context_url, metadata
		FROM tasks
		WHERE deleted = 0
		ORDER BY order_index ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTasks(rows)
}

// GetTaskByID returns a task by its ID
func (r *Repository) GetTaskByID(id string) (*domain.Task, error) {
	row := r.db.QueryRow(`
		SELECT id, title, notes, created_at, updated_at, due_date, start_date,
		       completed_at, project_id, section_id, parent_task_id, priority,
		       tags, status, repeat_rule, reminders, order_index, deleted,
		       kind, size, assignee, context_url, metadata
		FROM tasks
		WHERE id = ?
	`, id)

	return scanTask(row)
}

// SaveTask inserts or updates a task
func (r *Repository) SaveTask(task *domain.Task) error {
	tagsJSON, err := json.Marshal(task.Tags)
	if err != nil {
		return err
	}

	remindersJSON, err := json.Marshal(task.Reminders)
	if err != nil {
		return err
	}

	var metadataJSON []byte
	if task.Metadata != nil {
		metadataJSON, err = json.Marshal(task.Metadata)
		if err != nil {
			return err
		}
	}

	_, err = r.db.Exec(`
		INSERT OR REPLACE INTO tasks (
			id, title, notes, created_at, updated_at, due_date, start_date,
			completed_at, project_id, section_id, parent_task_id, priority,
			tags, status, repeat_rule, reminders, order_index, deleted,
			kind, size, assignee, context_url, metadata
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		task.ID,
		task.Title,
		nullString(task.Notes),
		task.CreatedAt.Format(time.RFC3339),
		task.UpdatedAt.Format(time.RFC3339),
		nullTime(task.DueDate),
		nullTime(task.StartDate),
		nullTime(task.CompletedAt),
		nullString(task.ProjectID),
		nullString(task.SectionID),
		nullString(task.ParentTaskID),
		string(task.Priority),
		string(tagsJSON),
		string(task.Status),
		nullString(task.RepeatRule),
		string(remindersJSON),
		task.OrderIndex,
		boolToInt(task.Deleted),
		nullString(string(task.Kind)),
		nullString(string(task.Size)),
		nullString(task.Assignee),
		nullString(task.ContextURL),
		nullBytes(metadataJSON),
	)

	return err
}

// DeleteTask soft-deletes a task
func (r *Repository) DeleteTask(id string) error {
	_, err := r.db.Exec(`UPDATE tasks SET deleted = 1, updated_at = ? WHERE id = ?`,
		time.Now().Format(time.RFC3339), id)
	return err
}

// Project operations

// GetAllProjects returns all non-deleted projects
func (r *Repository) GetAllProjects() ([]domain.Project, error) {
	rows, err := r.db.Query(`
		SELECT id, name, description, color, icon, order_index, is_inbox,
		       created_at, updated_at, deleted
		FROM projects
		WHERE deleted = 0
		ORDER BY order_index ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanProjects(rows)
}

// GetProjectByID returns a project by its ID
func (r *Repository) GetProjectByID(id string) (*domain.Project, error) {
	row := r.db.QueryRow(`
		SELECT id, name, description, color, icon, order_index, is_inbox,
		       created_at, updated_at, deleted
		FROM projects
		WHERE id = ?
	`, id)

	return scanProject(row)
}

// SaveProject inserts or updates a project
func (r *Repository) SaveProject(project *domain.Project) error {
	_, err := r.db.Exec(`
		INSERT OR REPLACE INTO projects (
			id, name, description, color, icon, order_index, is_inbox,
			created_at, updated_at, deleted
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		project.ID,
		project.Name,
		nullString(project.Description),
		nullString(project.Color),
		nullString(project.Icon),
		project.OrderIndex,
		boolToInt(project.IsInbox),
		project.CreatedAt.Format(time.RFC3339),
		project.UpdatedAt.Format(time.RFC3339),
		boolToInt(project.Deleted),
	)

	return err
}

// DeleteProject soft-deletes a project
func (r *Repository) DeleteProject(id string) error {
	_, err := r.db.Exec(`UPDATE projects SET deleted = 1, updated_at = ? WHERE id = ?`,
		time.Now().Format(time.RFC3339), id)
	return err
}

// Tag operations

// GetAllTags returns all non-deleted tags
func (r *Repository) GetAllTags() ([]domain.Tag, error) {
	rows, err := r.db.Query(`
		SELECT id, name, color, created_at, updated_at, deleted
		FROM tags
		WHERE deleted = 0
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTags(rows)
}

// SaveTag inserts or updates a tag
func (r *Repository) SaveTag(tag *domain.Tag) error {
	_, err := r.db.Exec(`
		INSERT OR REPLACE INTO tags (id, name, color, created_at, updated_at, deleted)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		tag.ID,
		tag.Name,
		nullString(tag.Color),
		tag.CreatedAt.Format(time.RFC3339),
		tag.UpdatedAt.Format(time.RFC3339),
		boolToInt(tag.Deleted),
	)

	return err
}

// DeleteTag soft-deletes a tag
func (r *Repository) DeleteTag(id string) error {
	_, err := r.db.Exec(`UPDATE tags SET deleted = 1, updated_at = ? WHERE id = ?`,
		time.Now().Format(time.RFC3339), id)
	return err
}

// Section operations

// GetSectionsByProject returns all sections for a project
func (r *Repository) GetSectionsByProject(projectID string) ([]domain.Section, error) {
	rows, err := r.db.Query(`
		SELECT id, project_id, name, order_index, created_at, updated_at, deleted
		FROM sections
		WHERE project_id = ? AND deleted = 0
		ORDER BY order_index ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanSections(rows)
}

// SaveSection inserts or updates a section
func (r *Repository) SaveSection(section *domain.Section) error {
	_, err := r.db.Exec(`
		INSERT OR REPLACE INTO sections (
			id, project_id, name, order_index, created_at, updated_at, deleted
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`,
		section.ID,
		section.ProjectID,
		section.Name,
		section.OrderIndex,
		section.CreatedAt.Format(time.RFC3339),
		section.UpdatedAt.Format(time.RFC3339),
		boolToInt(section.Deleted),
	)

	return err
}

// Helper functions for scanning

func scanTasks(rows *sql.Rows) ([]domain.Task, error) {
	var tasks []domain.Task
	for rows.Next() {
		task, err := scanTaskFromRows(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, rows.Err()
}

func scanTaskFromRows(rows *sql.Rows) (*domain.Task, error) {
	var task domain.Task
	var notes, dueDate, startDate, completedAt, projectID, sectionID sql.NullString
	var parentTaskID, repeatRule, kind, size, assignee, contextURL, metadata sql.NullString
	var createdAt, updatedAt string
	var priority, status, tagsJSON, remindersJSON string
	var deleted int

	err := rows.Scan(
		&task.ID, &task.Title, &notes, &createdAt, &updatedAt, &dueDate, &startDate,
		&completedAt, &projectID, &sectionID, &parentTaskID, &priority,
		&tagsJSON, &status, &repeatRule, &remindersJSON, &task.OrderIndex, &deleted,
		&kind, &size, &assignee, &contextURL, &metadata,
	)
	if err != nil {
		return nil, err
	}

	task.Notes = notes.String
	task.ProjectID = projectID.String
	task.SectionID = sectionID.String
	task.ParentTaskID = parentTaskID.String
	task.RepeatRule = repeatRule.String
	task.Assignee = assignee.String
	task.ContextURL = contextURL.String
	task.Priority = domain.TaskPriority(priority)
	task.Status = domain.TaskStatus(status)
	task.Kind = domain.TaskKind(kind.String)
	task.Size = domain.TaskSize(size.String)
	task.Deleted = deleted != 0

	task.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	task.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	if dueDate.Valid && dueDate.String != "" {
		t, _ := time.Parse(time.RFC3339, dueDate.String)
		task.DueDate = &t
	}
	if startDate.Valid && startDate.String != "" {
		t, _ := time.Parse(time.RFC3339, startDate.String)
		task.StartDate = &t
	}
	if completedAt.Valid && completedAt.String != "" {
		t, _ := time.Parse(time.RFC3339, completedAt.String)
		task.CompletedAt = &t
	}

	json.Unmarshal([]byte(tagsJSON), &task.Tags)
	json.Unmarshal([]byte(remindersJSON), &task.Reminders)

	if metadata.Valid && metadata.String != "" {
		json.Unmarshal([]byte(metadata.String), &task.Metadata)
	}

	if task.Tags == nil {
		task.Tags = []string{}
	}
	if task.Reminders == nil {
		task.Reminders = []domain.Reminder{}
	}

	return &task, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTask(row *sql.Row) (*domain.Task, error) {
	var task domain.Task
	var notes, dueDate, startDate, completedAt, projectID, sectionID sql.NullString
	var parentTaskID, repeatRule, kind, size, assignee, contextURL, metadata sql.NullString
	var createdAt, updatedAt string
	var priority, status, tagsJSON, remindersJSON string
	var deleted int

	err := row.Scan(
		&task.ID, &task.Title, &notes, &createdAt, &updatedAt, &dueDate, &startDate,
		&completedAt, &projectID, &sectionID, &parentTaskID, &priority,
		&tagsJSON, &status, &repeatRule, &remindersJSON, &task.OrderIndex, &deleted,
		&kind, &size, &assignee, &contextURL, &metadata,
	)
	if err != nil {
		return nil, err
	}

	task.Notes = notes.String
	task.ProjectID = projectID.String
	task.SectionID = sectionID.String
	task.ParentTaskID = parentTaskID.String
	task.RepeatRule = repeatRule.String
	task.Assignee = assignee.String
	task.ContextURL = contextURL.String
	task.Priority = domain.TaskPriority(priority)
	task.Status = domain.TaskStatus(status)
	task.Kind = domain.TaskKind(kind.String)
	task.Size = domain.TaskSize(size.String)
	task.Deleted = deleted != 0

	task.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	task.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	if dueDate.Valid && dueDate.String != "" {
		t, _ := time.Parse(time.RFC3339, dueDate.String)
		task.DueDate = &t
	}
	if startDate.Valid && startDate.String != "" {
		t, _ := time.Parse(time.RFC3339, startDate.String)
		task.StartDate = &t
	}
	if completedAt.Valid && completedAt.String != "" {
		t, _ := time.Parse(time.RFC3339, completedAt.String)
		task.CompletedAt = &t
	}

	json.Unmarshal([]byte(tagsJSON), &task.Tags)
	json.Unmarshal([]byte(remindersJSON), &task.Reminders)

	if metadata.Valid && metadata.String != "" {
		json.Unmarshal([]byte(metadata.String), &task.Metadata)
	}

	if task.Tags == nil {
		task.Tags = []string{}
	}
	if task.Reminders == nil {
		task.Reminders = []domain.Reminder{}
	}

	return &task, nil
}

func scanProjects(rows *sql.Rows) ([]domain.Project, error) {
	var projects []domain.Project
	for rows.Next() {
		var project domain.Project
		var description, color, icon sql.NullString
		var createdAt, updatedAt string
		var isInbox, deleted int

		err := rows.Scan(
			&project.ID, &project.Name, &description, &color, &icon,
			&project.OrderIndex, &isInbox, &createdAt, &updatedAt, &deleted,
		)
		if err != nil {
			return nil, err
		}

		project.Description = description.String
		project.Color = color.String
		project.Icon = icon.String
		project.IsInbox = isInbox != 0
		project.Deleted = deleted != 0
		project.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		project.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		projects = append(projects, project)
	}
	return projects, rows.Err()
}

func scanProject(row *sql.Row) (*domain.Project, error) {
	var project domain.Project
	var description, color, icon sql.NullString
	var createdAt, updatedAt string
	var isInbox, deleted int

	err := row.Scan(
		&project.ID, &project.Name, &description, &color, &icon,
		&project.OrderIndex, &isInbox, &createdAt, &updatedAt, &deleted,
	)
	if err != nil {
		return nil, err
	}

	project.Description = description.String
	project.Color = color.String
	project.Icon = icon.String
	project.IsInbox = isInbox != 0
	project.Deleted = deleted != 0
	project.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	project.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	return &project, nil
}

func scanTags(rows *sql.Rows) ([]domain.Tag, error) {
	var tags []domain.Tag
	for rows.Next() {
		var tag domain.Tag
		var color sql.NullString
		var createdAt, updatedAt string
		var deleted int

		err := rows.Scan(&tag.ID, &tag.Name, &color, &createdAt, &updatedAt, &deleted)
		if err != nil {
			return nil, err
		}

		tag.Color = color.String
		tag.Deleted = deleted != 0
		tag.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		tag.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func scanSections(rows *sql.Rows) ([]domain.Section, error) {
	var sections []domain.Section
	for rows.Next() {
		var section domain.Section
		var createdAt, updatedAt string
		var deleted int

		err := rows.Scan(
			&section.ID, &section.ProjectID, &section.Name,
			&section.OrderIndex, &createdAt, &updatedAt, &deleted,
		)
		if err != nil {
			return nil, err
		}

		section.Deleted = deleted != 0
		section.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		section.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		sections = append(sections, section)
	}
	return sections, rows.Err()
}

// Helper functions for null handling

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func nullTime(t *time.Time) sql.NullString {
	if t == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: t.Format(time.RFC3339), Valid: true}
}

func nullBytes(b []byte) sql.NullString {
	if len(b) == 0 {
		return sql.NullString{}
	}
	return sql.NullString{String: string(b), Valid: true}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
