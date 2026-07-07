package engine

import (
	"path/filepath"
	"testing"
)

func setupLogger(t *testing.T) (*Logger, *TaskStore, func()) {
	t.Helper()
	db, err := NewDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	return NewLogger(db), NewTaskStore(db), func() { db.Close() }
}

func TestLogger_StartAndFinish(t *testing.T) {
	logger, store, cleanup := setupLogger(t)
	defer cleanup()

	taskID, _ := store.Create(&Task{Name: "test", SourcePath: "/src", OutputPath: "/out"})

	logID, err := logger.Start(taskID)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if logID == 0 {
		t.Fatal("expected non-zero logID")
	}

	err = logger.Finish(logID, "success", 10, 2, "")
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}

	logs, err := logger.GetLogs(taskID, 10)
	if err != nil {
		t.Fatalf("GetLogs: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(logs))
	}
	if logs[0].Status != "success" {
		t.Errorf("status: got %q, want success", logs[0].Status)
	}
	if logs[0].NewFiles != 10 {
		t.Errorf("newFiles: got %d, want 10", logs[0].NewFiles)
	}
}

func TestLogger_FinishWithError(t *testing.T) {
	logger, store, cleanup := setupLogger(t)
	defer cleanup()

	taskID, _ := store.Create(&Task{Name: "test", SourcePath: "/src", OutputPath: "/out"})
	logID, _ := logger.Start(taskID)

	err := logger.Finish(logID, "failed", 0, 0, "permission denied")
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}

	logs, _ := logger.GetLogs(taskID, 10)
	if logs[0].Status != "failed" {
		t.Errorf("status: got %q, want failed", logs[0].Status)
	}
	if logs[0].ErrorMsg != "permission denied" {
		t.Errorf("errorMsg: got %q", logs[0].ErrorMsg)
	}
}
