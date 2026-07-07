package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanner_Scan(t *testing.T) {
	dir := t.TempDir()

	// 创建测试文件
	os.MkdirAll(filepath.Join(dir, "sub"), 0755)
	os.WriteFile(filepath.Join(dir, "movie.mp4"), []byte("test content for hash"), 0644)
	os.WriteFile(filepath.Join(dir, "sub", "show.mkv"), []byte("another file"), 0644)
	os.WriteFile(filepath.Join(dir, ".hidden"), []byte("hidden"), 0644)

	scanner := NewScanner()
	files, errs := scanner.Scan(dir)

	var got []FileInfo
	for f := range files {
		got = append(got, f)
	}

	// 检查错误 channel
	select {
	case e := <-errs:
		if e != nil {
			t.Fatalf("unexpected error: %v", e)
		}
	default:
	}

	if len(got) != 3 {
		t.Fatalf("expected 3 files, got %d", len(got))
	}
}

func TestScanner_ScanHashConsistency(t *testing.T) {
	dir := t.TempDir()
	content := []byte("hello world test content")
	os.WriteFile(filepath.Join(dir, "test.mp4"), content, 0644)

	scanner := NewScanner()
	files, _ := scanner.Scan(dir)

	var first FileInfo
	for f := range files {
		first = f
		break
	}

	// 再次扫描，hash 应一致
	files2, _ := scanner.Scan(dir)
	var second FileInfo
	for f := range files2 {
		second = f
		break
	}

	if first.Hash != second.Hash {
		t.Errorf("hash mismatch: %q vs %q", first.Hash, second.Hash)
	}
	if first.Hash == "" {
		t.Error("hash should not be empty")
	}
}

func TestScanner_ScanRelPath(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "Movies", "Action"), 0755)
	os.WriteFile(filepath.Join(dir, "Movies", "Action", "film.mp4"), []byte("data"), 0644)

	scanner := NewScanner()
	files, _ := scanner.Scan(dir)

	for f := range files {
		expected := "Movies/Action/film.mp4"
		if f.RelPath != expected {
			t.Errorf("RelPath: got %q, want %q", f.RelPath, expected)
		}
	}
}
