// Package engine implements the core streaming engine backed by SQLite.
package engine

import (
	"database/sql"
	"fmt"
)

// Engine orchestrates the complete scan -> filter -> generate -> copy -> index -> sync delete pipeline.
type Engine struct {
	db        *sql.DB
	taskStore *TaskStore
	logger    *Logger
	scanner   *Scanner
	filter    *Filter
	index     *Index
	generator *Generator
	copier    *Copier
	syncDel   *SyncDel
}

// New initializes the database and all sub-modules, returning a ready-to-use Engine.
func New(dbPath string) (*Engine, error) {
	db, err := NewDB(dbPath)
	if err != nil {
		return nil, fmt.Errorf("engine: init db: %w", err)
	}

	idx := NewIndex(db)

	return &Engine{
		db:        db,
		taskStore: NewTaskStore(db),
		logger:    NewLogger(db),
		scanner:   NewScanner(),
		filter:    NewFilter(),
		index:     idx,
		generator: NewGenerator(),
		copier:    NewCopier(),
		syncDel:   NewSyncDel(idx),
	}, nil
}

// Close closes the underlying database connection.
func (e *Engine) Close() error {
	return e.db.Close()
}

// TaskStore returns the TaskStore for use by CLI/API consumers.
func (e *Engine) TaskStore() *TaskStore {
	return e.taskStore
}

// Logger returns the Logger for use by CLI/API consumers.
func (e *Engine) Logger() *Logger {
	return e.logger
}

// Run executes the full pipeline for the given task.
func (e *Engine) Run(taskID int64) error {
	task, err := e.taskStore.Get(taskID)
	if err != nil {
		return fmt.Errorf("engine: load task %d: %w", taskID, err)
	}
	if !task.Enabled {
		return fmt.Errorf("engine: task %d is disabled", taskID)
	}

	logID, err := e.logger.Start(taskID)
	if err != nil {
		return fmt.Errorf("engine: start log: %w", err)
	}

	newFiles, deletedFiles, runErr := e.runTask(taskID, task)

	status := "success"
	errMsg := ""
	if runErr != nil {
		status = "failed"
		errMsg = runErr.Error()
	}

	if finishErr := e.logger.Finish(logID, status, newFiles, deletedFiles, errMsg); finishErr != nil {
		return fmt.Errorf("engine: finish log: %w", finishErr)
	}

	return runErr
}

func (e *Engine) runTask(taskID int64, task *Task) (newFiles, deletedFiles int, err error) {
	// 1. Scan
	files, scanErrs := e.scanner.Scan(task.SourcePath)

	// 2. Filter
	filtered := e.filter.Apply(task.FilterExtensions, task.MinSizeMB, files)

	// 3. Collect all file paths (for sync delete)
	keepPaths := make(map[string]bool)

	// 4. Process each file
	var errs []string
	for fi := range filtered {
		keepPaths[fi.RelPath] = true

		if fi.IsMedia {
			// Incremental check
			if task.Incremental && e.index.IsProcessed(taskID, fi) {
				continue
			}

			// Generate strm
			if err := e.generator.Generate(fi, task.StrmTemplate, task.TemplateVars, task.OutputPath); err != nil {
				errs = append(errs, fmt.Sprintf("generate %s: %v", fi.RelPath, err))
				continue
			}

			// Copy companion files
			if len(task.CompanionFiles) > 0 {
				if err := e.copier.Copy(fi, task.CompanionFiles, task.OutputPath); err != nil {
					errs = append(errs, fmt.Sprintf("copy %s: %v", fi.RelPath, err))
					continue
				}
			}

			// Mark as processed
			if err := e.index.Mark(taskID, fi); err != nil {
				errs = append(errs, fmt.Sprintf("mark %s: %v", fi.RelPath, err))
				continue
			}

			newFiles++
		}
	}

	// 5. Sync delete
	if task.SyncDelete {
		deleted, err := e.syncDel.Clean(taskID, task.OutputPath, keepPaths)
		if err != nil {
			return newFiles, deletedFiles, fmt.Errorf("sync delete: %w", err)
		}
		deletedFiles = len(deleted)
	}

	// 6. Check scan errors
	select {
	case scanErr := <-scanErrs:
		if scanErr != nil {
			return newFiles, deletedFiles, scanErr
		}
	default:
	}

	if len(errs) > 0 {
		return newFiles, deletedFiles, fmt.Errorf("engine: %d file error(s): %v", len(errs), errs)
	}

	return newFiles, deletedFiles, nil
}
