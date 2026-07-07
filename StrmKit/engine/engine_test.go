package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEngine_Run_FullFlow(t *testing.T) {
	srcDir := t.TempDir()
	outDir := t.TempDir()

	// Build test file structure
	os.MkdirAll(filepath.Join(srcDir, "Movies", "Action"), 0755)
	os.WriteFile(filepath.Join(srcDir, "Movies", "Action", "film.mp4"), make([]byte, 30<<20), 0644) // 30MB
	os.WriteFile(filepath.Join(srcDir, "Movies", "Action", "film.srt"), []byte("sub"), 0644)
	os.WriteFile(filepath.Join(srcDir, "Movies", "Action", "film.nfo"), []byte("nfo"), 0644)
	os.WriteFile(filepath.Join(srcDir, "Movies", "Action", "trailer.mp4"), make([]byte, 5<<20), 0644) // 5MB small file
	os.WriteFile(filepath.Join(srcDir, "Movies", "poster.jpg"), []byte("poster"), 0644)

	// Initialize engine
	dbPath := filepath.Join(t.TempDir(), "strmkit.db")
	engine, err := New(dbPath)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer engine.Close()

	// Create task
	taskID, err := engine.TaskStore().Create(&Task{
		Name:             "Integration Test",
		SourcePath:       srcDir,
		OutputPath:       outDir,
		StrmTemplate:     "{relative_path}",
		TemplateVars:     nil,
		FilterExtensions: []string{".mp4", ".mkv"},
		MinSizeMB:        10,
		CompanionFiles:   []string{".srt", ".nfo"},
		Incremental:      true,
		SyncDelete:       true,
		Enabled:          true,
	})
	if err != nil {
		t.Fatalf("Create task: %v", err)
	}

	// First run
	if err := engine.Run(taskID); err != nil {
		t.Fatalf("Run 1: %v", err)
	}

	// Verify strm files (only film.mp4 >= 10MB)
	filmStrm := filepath.Join(outDir, "Movies", "Action", "film.mp4.strm")
	if _, err := os.Stat(filmStrm); os.IsNotExist(err) {
		t.Error("film.mp4.strm should exist")
	}
	trailerStrm := filepath.Join(outDir, "Movies", "Action", "trailer.mp4.strm")
	if _, err := os.Stat(trailerStrm); !os.IsNotExist(err) {
		t.Error("trailer.mp4.strm should NOT exist (below min size)")
	}

	// Verify companion files
	filmSrt := filepath.Join(outDir, "Movies", "Action", "film.srt")
	filmNfo := filepath.Join(outDir, "Movies", "Action", "film.nfo")
	for _, p := range []string{filmSrt, filmNfo} {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			t.Errorf("companion %s should exist", p)
		}
	}

	// Second run — incremental, should skip all
	if err := engine.Run(taskID); err != nil {
		t.Fatalf("Run 2: %v", err)
	}
}

func TestEngine_Run_SyncDelete(t *testing.T) {
	srcDir := t.TempDir()
	outDir := t.TempDir()

	os.WriteFile(filepath.Join(srcDir, "keep.mp4"), make([]byte, 20<<20), 0644)
	os.WriteFile(filepath.Join(srcDir, "delete_me.mp4"), make([]byte, 20<<20), 0644)

	// Create old strm files in output directory (simulating previous run results)
	os.MkdirAll(outDir, 0755)
	os.WriteFile(filepath.Join(outDir, "keep.mp4.strm"), []byte("keep"), 0644)
	os.WriteFile(filepath.Join(outDir, "delete_me.mp4.strm"), []byte("delete"), 0644)
	os.WriteFile(filepath.Join(outDir, "orphan.mp4.strm"), []byte("orphan"), 0644) // source no longer exists

	dbPath := filepath.Join(t.TempDir(), "strmkit.db")
	engine, err := New(dbPath)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer engine.Close()

	taskID, err := engine.TaskStore().Create(&Task{
		Name:             "Delete Test",
		SourcePath:       srcDir,
		OutputPath:       outDir,
		StrmTemplate:     "{relative_path}",
		FilterExtensions: []string{".mp4"},
		MinSizeMB:        0,
		Incremental:      false,
		SyncDelete:       true,
		Enabled:          true,
	})
	if err != nil {
		t.Fatalf("Create task: %v", err)
	}

	// Pre-populate index with entries (simulating historical runs)
	idx := NewIndex(engine.db)
	idx.Mark(taskID, FileInfo{RelPath: "keep.mp4", Hash: "k", Size: 20 << 20})
	idx.Mark(taskID, FileInfo{RelPath: "delete_me.mp4", Hash: "d", Size: 20 << 20})
	idx.Mark(taskID, FileInfo{RelPath: "orphan.mp4", Hash: "o", Size: 5 << 20})

	// Remove delete_me.mp4 from source directory
	os.Remove(filepath.Join(srcDir, "delete_me.mp4"))

	// Run
	if err := engine.Run(taskID); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// orphan.mp4 and delete_me.mp4 strm should both be deleted
	for _, name := range []string{"delete_me.mp4.strm", "orphan.mp4.strm"} {
		if _, err := os.Stat(filepath.Join(outDir, name)); !os.IsNotExist(err) {
			t.Errorf("%s should have been deleted", name)
		}
	}
	// keep.mp4.strm should still exist
	if _, err := os.Stat(filepath.Join(outDir, "keep.mp4.strm")); os.IsNotExist(err) {
		t.Error("keep.mp4.strm should still exist")
	}
}

func TestEngine_Run_FileErrorContinuesProcessing(t *testing.T) {
	srcDir := t.TempDir()
	outDir := t.TempDir()

	// Create two media files: one at root, one in a subdirectory
	os.WriteFile(filepath.Join(srcDir, "good.mp4"), make([]byte, 20<<20), 0644)
	os.MkdirAll(filepath.Join(srcDir, "subdir"), 0755)
	os.WriteFile(filepath.Join(srcDir, "subdir", "bad.mp4"), make([]byte, 20<<20), 0644)

	// Sabotage output: create a FILE named "subdir" (not a directory)
	// so MkdirAll fails when the generator tries to create output/subdir/bad.mp4.strm
	os.WriteFile(filepath.Join(outDir, "subdir"), []byte("block"), 0644)

	dbPath := filepath.Join(t.TempDir(), "strmkit.db")
	engine, err := New(dbPath)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer engine.Close()

	taskID, err := engine.TaskStore().Create(&Task{
		Name:             "Partial Failure Test",
		SourcePath:       srcDir,
		OutputPath:       outDir,
		StrmTemplate:     "{relative_path}",
		FilterExtensions: []string{".mp4"},
		MinSizeMB:        0,
		Incremental:      false,
		SyncDelete:       false,
		Enabled:          true,
	})
	if err != nil {
		t.Fatalf("Create task: %v", err)
	}

	runErr := engine.Run(taskID)
	if runErr == nil {
		t.Fatal("expected an error due to the sabotaged subdirectory, got nil")
	}

	// good.mp4.strm should still have been created despite the error on bad.mp4
	goodStrm := filepath.Join(outDir, "good.mp4.strm")
	if _, err := os.Stat(goodStrm); os.IsNotExist(err) {
		t.Error("good.mp4.strm should exist — file errors must not block other files")
	}

	// bad.mp4.strm should NOT exist (its generation was blocked);
	// stat fails with ENOTDIR because subdir is a file, not ENOENT.
	badStrm := filepath.Join(outDir, "subdir", "bad.mp4.strm")
	if _, err := os.Stat(badStrm); err == nil {
		t.Error("bad.mp4.strm should NOT exist — its directory was blocked")
	}

	t.Logf("run error (expected): %v", runErr)
}
