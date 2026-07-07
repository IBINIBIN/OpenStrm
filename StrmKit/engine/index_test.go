package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func setupIndex(t *testing.T) (*Index, *TaskStore, func()) {
	t.Helper()
	db, err := NewDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	return NewIndex(db), NewTaskStore(db), func() { db.Close() }
}

func TestIndex_IsProcessed(t *testing.T) {
	ix, store, cleanup := setupIndex(t)
	defer cleanup()

	taskID, _ := store.Create(&Task{Name: "t", SourcePath: "/src", OutputPath: "/out"})

	fi := FileInfo{RelPath: "movie.mp4", Hash: "abc123", Size: 1000}
	if ix.IsProcessed(taskID, fi) {
		t.Fatal("should not be processed yet")
	}

	ix.Mark(taskID, fi)
	if !ix.IsProcessed(taskID, fi) {
		t.Fatal("should be processed now")
	}
}

func TestIndex_IsProcessed_HashChanged(t *testing.T) {
	ix, store, cleanup := setupIndex(t)
	defer cleanup()

	taskID, _ := store.Create(&Task{Name: "t", SourcePath: "/src", OutputPath: "/out"})

	fi1 := FileInfo{RelPath: "movie.mp4", Hash: "abc123", Size: 1000}
	ix.Mark(taskID, fi1)

	fi2 := FileInfo{RelPath: "movie.mp4", Hash: "def456", Size: 1000}
	if ix.IsProcessed(taskID, fi2) {
		t.Fatal("hash changed, should not be processed")
	}
}

func TestIndex_CleanOrphans(t *testing.T) {
	ix, store, cleanup := setupIndex(t)
	defer cleanup()

	dir := t.TempDir()
	taskID, _ := store.Create(&Task{Name: "t", SourcePath: "/src", OutputPath: "/out"})

	// 创建假的 strm 文件（对应 index 中的 old.mp4）
	strmPath := filepath.Join(dir, "old.mp4.strm")
	os.WriteFile(strmPath, []byte("content"), 0644)

	// 索引中有两条记录
	ix.Mark(taskID, FileInfo{RelPath: "old.mp4", Hash: "aaa", Size: 100})
	ix.Mark(taskID, FileInfo{RelPath: "keep.mp4", Hash: "bbb", Size: 200})

	// keep 中只有 keep.mp4
	keep := map[string]bool{"keep.mp4": true}

	deleted, err := ix.CleanOrphans(taskID, dir, keep)
	if err != nil {
		t.Fatalf("CleanOrphans: %v", err)
	}
	if deleted != 1 {
		t.Errorf("expected 1 deleted, got %d", deleted)
	}

	// old 的索引应被删除
	if ix.IsProcessed(taskID, FileInfo{RelPath: "old.mp4", Hash: "aaa", Size: 100}) {
		t.Error("old should not be in index after clean")
	}
	// keep 的索引应保留
	if !ix.IsProcessed(taskID, FileInfo{RelPath: "keep.mp4", Hash: "bbb", Size: 200}) {
		t.Error("keep should still be in index")
	}

	// old.strm 应从磁盘删除
	if _, err := os.Stat(strmPath); !os.IsNotExist(err) {
		t.Error("old.strm should be deleted from disk")
	}
}
