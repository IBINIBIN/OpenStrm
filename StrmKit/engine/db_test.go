package engine

import (
	"path/filepath"
	"testing"
)

func TestNewDB_CreatesTables(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("NewDB failed: %v", err)
	}
	defer db.Close()

	// 验证三张表存在
	tables := []string{"tasks", "file_index", "task_logs"}
	for _, name := range tables {
		var count int
		err := db.QueryRow(
			"SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?",
			name,
		).Scan(&count)
		if err != nil {
			t.Fatalf("query for table %s failed: %v", name, err)
		}
		if count != 1 {
			t.Errorf("table %s does not exist", name)
		}
	}
}

func TestNewDB_FileNotExists(t *testing.T) {
	db, err := NewDB("/nonexistent/dir/test.db")
	if err == nil {
		db.Close()
		t.Fatal("expected error for nonexistent path")
	}
}
