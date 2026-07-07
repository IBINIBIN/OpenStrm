package cmd

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"strmkit/engine"
)

func TestShowCmd(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	store := eng.TaskStore()
	task := &engine.Task{
		Name:             "my-lib",
		SourcePath:       "/mnt/media",
		OutputPath:       "/mnt/strm",
		StrmTemplate:     "{base_url}/{relative_path}",
		TemplateVars:     map[string]string{"base_url": "http://nas:8080"},
		FilterExtensions: []string{".mp4", ".mkv"},
		MinSizeMB:        10,
		CompanionFiles:   []string{".srt", ".nfo"},
		Incremental:      true,
		SyncDelete:       true,
		Enabled:          true,
	}
	id, _ := store.Create(task)

	rootCmd.SetArgs([]string{"show", formatInt(id), "--db", dbPath})
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.Execute()

	output := out.String()
	for _, expect := range []string{
		"my-lib", "/mnt/media", "/mnt/strm",
		"{base_url}/{relative_path}", "10 MB",
		".mp4", ".srt", "true",
	} {
		if !strings.Contains(output, expect) {
			t.Errorf("output should contain %q, got: %s", expect, output)
		}
	}
}

func TestShowCmd_NotFound(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	eng, err := engine.New(dbPath)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	defer eng.Close()

	rootCmd.SetArgs([]string{"show", "999", "--db", dbPath})
	err = rootCmd.Execute()
	if err == nil {
		t.Error("expected error for non-existent task")
	}
}

func formatInt(n int64) string {
	return fmt.Sprintf("%d", n)
}
