// cmd/delete_test.go
package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"strmkit/engine"
)

func TestDeleteCmd(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	store := eng.TaskStore()
	id, _ := store.Create(&engine.Task{Name: "to-delete", SourcePath: "/s", OutputPath: "/o"})

	// delete 命令，用 --yes 跳过交互
	rootCmd.SetArgs([]string{"delete", formatInt(id), "--yes", "--db", dbPath})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.Execute()

	// 验证任务已被删除
	_, err = store.Get(id)
	if err == nil {
		t.Error("task should have been deleted")
	}

	output := out.String()
	if !strings.Contains(output, "deleted") {
		t.Errorf("expected 'deleted' in output: %s", output)
	}
}

func TestDeleteCmd_NotFound(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	rootCmd.SetArgs([]string{"delete", "999", "--yes", "--db", dbPath})
	err = rootCmd.Execute()
	if err == nil {
		t.Error("expected error for non-existent task")
	}
}
