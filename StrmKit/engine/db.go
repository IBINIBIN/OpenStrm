package engine

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var schema = `
CREATE TABLE IF NOT EXISTS tasks (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    name          TEXT NOT NULL,
    source_path   TEXT NOT NULL,
    output_path   TEXT NOT NULL,
    strm_template TEXT NOT NULL DEFAULT '{base_url}/{relative_path}',
    template_vars TEXT NOT NULL DEFAULT '{}',
    filter_extensions TEXT NOT NULL DEFAULT '[]',
    min_size_mb   INTEGER NOT NULL DEFAULT 0,
    companion_files   TEXT NOT NULL DEFAULT '[]',
    incremental   INTEGER NOT NULL DEFAULT 1,
    sync_delete   INTEGER NOT NULL DEFAULT 1,
    enabled       INTEGER NOT NULL DEFAULT 1,
    created_at    TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS file_index (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id     INTEGER NOT NULL,
    file_hash   TEXT NOT NULL,
    source_path TEXT NOT NULL,
    file_size   INTEGER NOT NULL DEFAULT 0,
    mod_time    TEXT NOT NULL DEFAULT (datetime('now')),
    created_at  TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    UNIQUE(task_id, source_path)
);

CREATE TABLE IF NOT EXISTS task_logs (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id       INTEGER NOT NULL,
    status        TEXT NOT NULL DEFAULT 'running',
    new_files     INTEGER NOT NULL DEFAULT 0,
    deleted_files INTEGER NOT NULL DEFAULT 0,
    error_msg     TEXT NOT NULL DEFAULT '',
    started_at    TEXT NOT NULL DEFAULT (datetime('now')),
    finished_at   TEXT NULL,
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_file_index_task ON file_index(task_id);
CREATE INDEX IF NOT EXISTS idx_task_logs_task ON task_logs(task_id);
`

func NewDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// 启用 WAL 模式和 foreign keys
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, err
		}
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
