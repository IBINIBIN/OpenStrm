package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"strmkit/engine"
)

func TestCreateCmd(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	// 用 temp DB 初始化 engine
	var err error
	eng, err = engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	// 注册 create 命令（如果在 init 中已注册则不需要）
	rootCmd.SetArgs([]string{"create",
		"--name", "test-movie",
		"--source", "/mnt/movies",
		"--output", "/mnt/strm",
		"--db", dbPath,
	})

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, "created") {
		t.Errorf("expected 'created' in output, got: %s", output)
	}

	// PersistentPostRunE closed the engine; re-open to verify
	verify, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("verify engine.New: %v", err)
	}
	defer verify.Close()

	tasks, err := verify.TaskStore().List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Name != "test-movie" {
		t.Errorf("name: got %q, want test-movie", tasks[0].Name)
	}
	// 验证默认值生效
	if !tasks[0].Incremental {
		t.Error("Incremental should default to true")
	}
	if !tasks[0].SyncDelete {
		t.Error("SyncDelete should default to true")
	}
}

func TestCreateCmd_NoIncremental(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	var err error
	eng, err = engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	rootCmd.SetArgs([]string{"create",
		"--name", "t2",
		"--source", "/src",
		"--output", "/out",
		"--no-incremental",
		"--no-sync-delete",
		"--db", dbPath,
	})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.Execute()

	// PersistentPostRunE closed the engine; re-open to verify
	verify, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("verify engine.New: %v", err)
	}
	defer verify.Close()

	tasks, err := verify.TaskStore().List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Incremental {
		t.Error("Incremental should be false with --no-incremental")
	}
	if tasks[0].SyncDelete {
		t.Error("SyncDelete should be false with --no-sync-delete")
	}
}
