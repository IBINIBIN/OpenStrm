package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopier_Copy(t *testing.T) {
	srcDir := t.TempDir()
	outDir := filepath.Join(t.TempDir(), "strm")

	// 创建源文件结构
	os.MkdirAll(filepath.Join(srcDir, "Movies"), 0755)
	os.WriteFile(filepath.Join(srcDir, "Movies", "film.mp4"), []byte("video"), 0644)
	os.WriteFile(filepath.Join(srcDir, "Movies", "film.srt"), []byte("subtitle"), 0644)
	os.WriteFile(filepath.Join(srcDir, "Movies", "film.nfo"), []byte("metadata"), 0644)
	os.WriteFile(filepath.Join(srcDir, "Movies", "other.mp4"), []byte("other"), 0644)
	// other.mp4 没有配套文件 — 在真实场景中 other 不会触发 copy（因为它不是 scan 对象）
	// 但我们仍然要确保 copy 只复制同名配套文件

	c := NewCopier()
	fi := FileInfo{
		AbsPath: filepath.Join(srcDir, "Movies", "film.mp4"),
		RelPath: "Movies/film.mp4",
		Name:    "film.mp4",
		IsMedia: true,
	}

	err := c.Copy(fi, []string{".srt", ".nfo", ".jpg"}, outDir)
	if err != nil {
		t.Fatalf("Copy: %v", err)
	}

	// 验证配套文件被复制
	for _, ext := range []string{".srt", ".nfo"} {
		path := filepath.Join(outDir, "Movies", "film"+ext)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("companion file %s not copied", path)
		}
	}

	// 验证不存在的配套文件不会报错
	jpgPath := filepath.Join(outDir, "Movies", "film.jpg")
	if _, err := os.Stat(jpgPath); !os.IsNotExist(err) {
		t.Error("film.jpg should not exist")
	}
}

func TestCopier_Copy_NoCompanions(t *testing.T) {
	srcDir := t.TempDir()
	outDir := filepath.Join(t.TempDir(), "strm")

	os.MkdirAll(filepath.Join(srcDir, "Movies"), 0755)
	os.WriteFile(filepath.Join(srcDir, "Movies", "lonely.mp4"), []byte("video"), 0644)

	c := NewCopier()
	fi := FileInfo{
		AbsPath: filepath.Join(srcDir, "Movies", "lonely.mp4"),
		RelPath: "Movies/lonely.mp4",
		Name:    "lonely.mp4",
		IsMedia: true,
	}

	// 不应报错
	err := c.Copy(fi, []string{".srt", ".ass"}, outDir)
	if err != nil {
		t.Fatalf("Copy should not error when no companions: %v", err)
	}
}
