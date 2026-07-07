package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"strmkit/engine"
)

func TestListCmd(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	// 创建一些任务
	store := eng.TaskStore()
	store.Create(&engine.Task{Name: "movies", SourcePath: "/src", OutputPath: "/out"})
	store.Create(&engine.Task{Name: "shows", SourcePath: "/src2", OutputPath: "/out2", SyncDelete: false})

	rootCmd.SetArgs([]string{"list", "--db", dbPath})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.Execute()

	output := out.String()
	for _, expect := range []string{"movies", "shows", "/src", "/out"} {
		if !strings.Contains(output, expect) {
			t.Errorf("output should contain %q, got: %s", expect, output)
		}
	}
}

func TestListCmd_Empty(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	rootCmd.SetArgs([]string{"list", "--db", dbPath})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.Execute()

	// 空列表不应 crash
	output := out.String()
	if strings.TrimSpace(output) != "" {
		// 可能有表头，不强制要求空输出
		t.Logf("empty list output: %s", output)
	}
}
