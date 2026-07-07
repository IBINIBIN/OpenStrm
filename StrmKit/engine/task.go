package engine

import (
	"database/sql"
	"encoding/json"
	"time"
)

type Task struct {
	ID               int64             `json:"id"`
	Name             string            `json:"name"`
	SourcePath       string            `json:"source_path"`
	OutputPath       string            `json:"output_path"`
	StrmTemplate     string            `json:"strm_template"`
	TemplateVars     map[string]string `json:"template_vars"`
	FilterExtensions []string          `json:"filter_extensions"`
	MinSizeMB        int64             `json:"min_size_mb"`
	CompanionFiles   []string          `json:"companion_files"`
	Incremental      bool              `json:"incremental"`
	SyncDelete       bool              `json:"sync_delete"`
	Enabled          bool              `json:"enabled"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

type TaskStore struct {
	db *sql.DB
}

func NewTaskStore(db *sql.DB) *TaskStore {
	return &TaskStore{db: db}
}

func (s *TaskStore) Create(t *Task) (int64, error) {
	tvJSON, err := marshalJSONField(t.TemplateVars)
	if err != nil {
		return 0, err
	}
	feJSON, err := marshalJSONField(t.FilterExtensions)
	if err != nil {
		return 0, err
	}
	cfJSON, err := marshalJSONField(t.CompanionFiles)
	if err != nil {
		return 0, err
	}

	res, err := s.db.Exec(
		`INSERT INTO tasks (name, source_path, output_path, strm_template, template_vars,
		 filter_extensions, min_size_mb, companion_files, incremental, sync_delete, enabled)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.Name, t.SourcePath, t.OutputPath, t.StrmTemplate, string(tvJSON),
		string(feJSON), t.MinSizeMB, string(cfJSON),
		boolToInt(t.Incremental), boolToInt(t.SyncDelete), boolToInt(t.Enabled),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *TaskStore) Get(id int64) (*Task, error) {
	row := s.db.QueryRow(
		`SELECT id, name, source_path, output_path, strm_template, template_vars,
		 filter_extensions, min_size_mb, companion_files, incremental, sync_delete, enabled,
		 created_at, updated_at FROM tasks WHERE id = ?`, id,
	)
	return scanTask(row)
}

func (s *TaskStore) List() ([]*Task, error) {
	rows, err := s.db.Query(
		`SELECT id, name, source_path, output_path, strm_template, template_vars,
		 filter_extensions, min_size_mb, companion_files, incremental, sync_delete, enabled,
		 created_at, updated_at FROM tasks ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		t, err := scanTaskFromRows(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (s *TaskStore) Update(t *Task) error {
	tvJSON, err := marshalJSONField(t.TemplateVars)
	if err != nil {
		return err
	}
	feJSON, err := marshalJSONField(t.FilterExtensions)
	if err != nil {
		return err
	}
	cfJSON, err := marshalJSONField(t.CompanionFiles)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(
		`UPDATE tasks SET name=?, source_path=?, output_path=?, strm_template=?,
		 template_vars=?, filter_extensions=?, min_size_mb=?, companion_files=?,
		 incremental=?, sync_delete=?, enabled=?, updated_at=datetime('now')
		 WHERE id=?`,
		t.Name, t.SourcePath, t.OutputPath, t.StrmTemplate, string(tvJSON),
		string(feJSON), t.MinSizeMB, string(cfJSON),
		boolToInt(t.Incremental), boolToInt(t.SyncDelete), boolToInt(t.Enabled), t.ID,
	)
	return err
}

func (s *TaskStore) Delete(id int64) error {
	_, err := s.db.Exec("DELETE FROM tasks WHERE id = ?", id)
	return err
}

// --- helpers ---

// scanner matches both *sql.Row and *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

// scanTaskFrom scans a single row into a Task using either *sql.Row or *sql.Rows.
func scanTaskFrom(s scanner) (*Task, error) {
	t := &Task{}
	var tvJSON, feJSON, cfJSON string
	var incremental, syncDelete, enabled int
	var createdAt, updatedAt string

	err := s.Scan(&t.ID, &t.Name, &t.SourcePath, &t.OutputPath, &t.StrmTemplate,
		&tvJSON, &feJSON, &t.MinSizeMB, &cfJSON,
		&incremental, &syncDelete, &enabled, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal([]byte(tvJSON), &t.TemplateVars); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(feJSON), &t.FilterExtensions); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(cfJSON), &t.CompanionFiles); err != nil {
		return nil, err
	}
	t.Incremental = intToBool(incremental)
	t.SyncDelete = intToBool(syncDelete)
	t.Enabled = intToBool(enabled)
	t.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		return nil, err
	}
	t.UpdatedAt, err = time.Parse("2006-01-02 15:04:05", updatedAt)
	if err != nil {
		return nil, err
	}

	if t.TemplateVars == nil {
		t.TemplateVars = map[string]string{}
	}
	if t.FilterExtensions == nil {
		t.FilterExtensions = []string{}
	}
	if t.CompanionFiles == nil {
		t.CompanionFiles = []string{}
	}
	return t, nil
}

func scanTask(row *sql.Row) (*Task, error) {
	return scanTaskFrom(row)
}

func scanTaskFromRows(rows *sql.Rows) (*Task, error) {
	return scanTaskFrom(rows)
}

// marshalJSONField marshals v to JSON. If v is nil, it returns "{}" or "[]" as
// appropriate so the database never stores the literal "null".
func marshalJSONField(v any) ([]byte, error) {
	if v == nil {
		return []byte("{}"), nil
	}
	switch val := v.(type) {
	case map[string]string:
		if val == nil {
			return []byte("{}"), nil
		}
	case []string:
		if val == nil {
			return []byte("[]"), nil
		}
	}
	return json.Marshal(v)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func intToBool(i int) bool {
	return i != 0
}
