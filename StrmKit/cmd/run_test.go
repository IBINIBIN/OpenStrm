package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"strmkit/engine"
)

func TestRunCmd(t *testing.T) {
	srcDir := t.TempDir()
	outDir := t.TempDir()

	// 创建测试媒体文件
	os.WriteFile(filepath.Join(srcDir, "movie.mp4"), make([]byte, 20<<20), 0644)

	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	store := eng.TaskStore()
	task := &engine.Task{
		Name:             "run-test",
		SourcePath:       srcDir,
		OutputPath:       outDir,
		StrmTemplate:     "{relative_path}",
		FilterExtensions: []string{".mp4"},
		Incremental:      true,
		SyncDelete:       true,
		Enabled:          true,
	}
	id, _ := store.Create(task)

	rootCmd.SetArgs([]string{"run", formatInt(id), "--db", dbPath})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.Execute()

	output := out.String()
	for _, keyword := range []string{"success", "run-test"} {
		if !strings.Contains(output, keyword) {
			t.Errorf("output should contain %q: %s", keyword, output)
		}
	}

	// 验证 strm 文件确实生成了
	if _, err := os.Stat(filepath.Join(outDir, "movie.mp4.strm")); os.IsNotExist(err) {
		t.Error("strm file should have been created")
	}
}

func TestRunCmd_DisabledTask(t *testing.T) {
	srcDir := t.TempDir()
	outDir := t.TempDir()
	os.WriteFile(filepath.Join(srcDir, "movie.mp4"), make([]byte, 20<<20), 0644)

	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	store := eng.TaskStore()
	task := &engine.Task{
		Name:             "disabled-task",
		SourcePath:       srcDir,
		OutputPath:       outDir,
		FilterExtensions: []string{".mp4"},
		Enabled:          false,
	}
	id, _ := store.Create(task)

	// 不带 --force 应失败
	rootCmd.SetArgs([]string{"run", formatInt(id), "--db", dbPath})
	err = rootCmd.Execute()
	if err == nil {
		t.Error("expected error for disabled task without --force")
	}

	// 带 --force 应成功
	rootCmd.SetArgs([]string{"run", formatInt(id), "--force", "--db", dbPath})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("run --force: %v (output: %s)", err, out.String())
	}
	if !strings.Contains(out.String(), "success") {
		t.Errorf("expected success: %s", out.String())
	}
}
