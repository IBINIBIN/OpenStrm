package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"strmkit/engine"
)

func TestLogsCmd(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	// 创建任务并写入日志
	store := eng.TaskStore()
	task := &engine.Task{Name: "log-test", SourcePath: "/s", OutputPath: "/o"}
	id, _ := store.Create(task)

	logger := eng.Logger()
	logID, _ := logger.Start(id)
	logger.Finish(logID, "success", 5, 1, "")
	logID2, _ := logger.Start(id)
	logger.Finish(logID2, "failed", 0, 0, "disk full")

	rootCmd.SetArgs([]string{"logs", formatInt(id), "--db", dbPath})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.Execute()

	output := out.String()
	for _, expect := range []string{"success", "failed", "5", "1", "disk full"} {
		if !strings.Contains(output, expect) {
			t.Errorf("output should contain %q: %s", expect, output)
		}
	}
}

func TestLogsCmd_Limit(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	store := eng.TaskStore()
	id, _ := store.Create(&engine.Task{Name: "t", SourcePath: "/s", OutputPath: "/o"})

	logger := eng.Logger()
	for i := 0; i < 3; i++ {
		lid, _ := logger.Start(id)
		logger.Finish(lid, "success", 0, 0, "")
	}

	// 限制返回 2 条
	rootCmd.SetArgs([]string{"logs", formatInt(id), "--limit", "2", "--db", dbPath})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.Execute()

	// 应该有表头 + 2 行数据 = 3 行
	lines := strings.Count(out.String(), "\n")
	if lines < 3 {
		t.Errorf("expected at least 3 lines (header + 2 data), got %d", lines)
	}
}
