package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"strmkit/engine"
)

func TestEditCmd(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	store := eng.TaskStore()
	task := &engine.Task{
		Name:       "original",
		SourcePath: "/src",
		OutputPath: "/out",
	}
	id, _ := store.Create(task)

	// 修改名称
	rootCmd.SetArgs([]string{"edit", formatInt(id),
		"--name", "renamed",
		"--min-size", "20",
		"--db", dbPath,
	})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.Execute()

	updated, _ := store.Get(id)
	if updated.Name != "renamed" {
		t.Errorf("name: got %q, want renamed", updated.Name)
	}
	if updated.MinSizeMB != 20 {
		t.Errorf("minSize: got %d, want 20", updated.MinSizeMB)
	}
	// 未传入的字段应保持原值
	if updated.SourcePath != "/src" {
		t.Errorf("source: got %q, want /src (unchanged)", updated.SourcePath)
	}

	output := out.String()
	if !strings.Contains(output, "updated") {
		t.Errorf("expected 'updated' in output: %s", output)
	}
}

func TestEditCmd_NotFound(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	rootCmd.SetArgs([]string{"edit", "999", "--name", "x", "--db", dbPath})
	err = rootCmd.Execute()
	if err == nil {
		t.Error("expected error for non-existent task")
	}
}
