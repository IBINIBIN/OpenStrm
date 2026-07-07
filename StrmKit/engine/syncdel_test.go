package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSyncDel_Clean(t *testing.T) {
	dir := t.TempDir()
	db, err := NewDB(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("NewDB: %v", err)
	}
	defer db.Close()

	store := NewTaskStore(db)
	idx := NewIndex(db)

	taskID, _ := store.Create(&Task{Name: "t", SourcePath: "/src", OutputPath: "/out"})

	// 创建 strm 文件和配套文件
	os.MkdirAll(filepath.Join(dir, "strm", "Movies"), 0755)
	os.WriteFile(filepath.Join(dir, "strm", "Movies", "old.mp4.strm"), []byte("x"), 0644)
	os.WriteFile(filepath.Join(dir, "strm", "Movies", "old.srt"), []byte("sub"), 0644)
	os.WriteFile(filepath.Join(dir, "strm", "Movies", "keep.mp4.strm"), []byte("x"), 0644)
	os.WriteFile(filepath.Join(dir, "strm", "Movies", "keep.srt"), []byte("sub"), 0644)

	// 索引记录
	idx.Mark(taskID, FileInfo{RelPath: "Movies/old.mp4", Hash: "a", Size: 1})
	idx.Mark(taskID, FileInfo{RelPath: "Movies/keep.mp4", Hash: "b", Size: 2})

	sd := &SyncDel{index: idx}
	keep := map[string]bool{"Movies/keep.mp4": true}

	deleted, err := sd.Clean(taskID, filepath.Join(dir, "strm"), keep)
	if err != nil {
		t.Fatalf("Clean: %v", err)
	}
	if len(deleted) != 1 {
		t.Errorf("expected 1 deleted, got %d", len(deleted))
	}

	// 验证 old 的 strm 被删除
	if _, err := os.Stat(filepath.Join(dir, "strm", "Movies", "old.mp4.strm")); !os.IsNotExist(err) {
		t.Error("old strm should be deleted")
	}
	// 验证 old 的配套文件也被删除
	if _, err := os.Stat(filepath.Join(dir, "strm", "Movies", "old.srt")); !os.IsNotExist(err) {
		t.Error("old companion should be deleted")
	}
	// 验证 keep 仍在
	if _, err := os.Stat(filepath.Join(dir, "strm", "Movies", "keep.mp4.strm")); os.IsNotExist(err) {
		t.Error("keep strm should still exist")
	}
	if _, err := os.Stat(filepath.Join(dir, "strm", "Movies", "keep.srt")); os.IsNotExist(err) {
		t.Error("keep companion should still exist")
	}
}
