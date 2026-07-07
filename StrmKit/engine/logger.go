package engine

import (
	"database/sql"
	"time"
)

type TaskLog struct {
	ID           int64      `json:"id"`
	TaskID       int64      `json:"task_id"`
	Status       string     `json:"status"`
	NewFiles     int        `json:"new_files"`
	DeletedFiles int        `json:"deleted_files"`
	ErrorMsg     string     `json:"error_msg"`
	StartedAt    time.Time  `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
}

type Logger struct {
	db *sql.DB
}

func NewLogger(db *sql.DB) *Logger {
	return &Logger{db: db}
}

func (l *Logger) Start(taskID int64) (int64, error) {
	res, err := l.db.Exec(
		"INSERT INTO task_logs (task_id, status) VALUES (?, 'running')",
		taskID,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (l *Logger) Finish(logID int64, status string, newFiles, deleted int, errMsg string) error {
	_, err := l.db.Exec(
		`UPDATE task_logs SET status=?, new_files=?, deleted_files=?,
		 error_msg=?, finished_at=datetime('now') WHERE id=?`,
		status, newFiles, deleted, errMsg, logID,
	)
	return err
}

func (l *Logger) GetLogs(taskID int64, limit int) ([]*TaskLog, error) {
	rows, err := l.db.Query(
		`SELECT id, task_id, status, new_files, deleted_files, error_msg, started_at, finished_at
		 FROM task_logs WHERE task_id = ? ORDER BY id DESC LIMIT ?`,
		taskID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*TaskLog
	for rows.Next() {
		lg := &TaskLog{}
		var startedAt, finishedAt string
		err := rows.Scan(&lg.ID, &lg.TaskID, &lg.Status, &lg.NewFiles,
			&lg.DeletedFiles, &lg.ErrorMsg, &startedAt, &finishedAt)
		if err != nil {
			return nil, err
		}
		lg.StartedAt, _ = time.Parse("2006-01-02 15:04:05", startedAt)
		if finishedAt != "" {
			t, _ := time.Parse("2006-01-02 15:04:05", finishedAt)
			lg.FinishedAt = &t
		}
		logs = append(logs, lg)
	}
	return logs, rows.Err()
}
