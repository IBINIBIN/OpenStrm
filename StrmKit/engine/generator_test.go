package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerator_Generate(t *testing.T) {
	dir := t.TempDir()
	outputDir := filepath.Join(dir, "strm")

	g := NewGenerator()
	fi := FileInfo{
		RelPath: "Movies/Action/film.mp4",
		Name:    "film.mp4",
	}

	vars := map[string]string{"base_url": "http://192.168.1.100:8080"}
	tmpl := "{base_url}/{relative_path}"

	err := g.Generate(fi, tmpl, vars, outputDir)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	// 验证文件内容
	strmPath := filepath.Join(outputDir, "Movies", "Action", "film.mp4.strm")
	data, err := os.ReadFile(strmPath)
	if err != nil {
		t.Fatalf("read strm: %v", err)
	}

	expected := "http://192.168.1.100:8080/Movies/Action/film.mp4"
	if string(data) != expected {
		t.Errorf("content:\n  got  %q\n  want %q", string(data), expected)
	}
}

func TestGenerator_BuiltinVars(t *testing.T) {
	dir := t.TempDir()
	outputDir := filepath.Join(dir, "strm")

	g := NewGenerator()
	fi := FileInfo{
		RelPath: "Shows/series.mkv",
		Name:    "series.mkv",
	}

	tests := []struct {
		name, template, expected string
	}{
		{"filename", "{filename}", "series.mkv"},
		{"name", "{name}", "series"},
		{"ext", "{ext}", ".mkv"},
		{"relative_path", "{relative_path}", "Shows/series.mkv"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outDir := filepath.Join(outputDir, tt.name)
			err := g.Generate(fi, tt.template, nil, outDir)
			if err != nil {
				t.Fatalf("Generate: %v", err)
			}
			strmPath := filepath.Join(outDir, "Shows", "series.mkv.strm")
			data, _ := os.ReadFile(strmPath)
			if string(data) != tt.expected {
				t.Errorf("got %q, want %q", string(data), tt.expected)
			}
		})
	}
}

func TestGenerator_GenerateWithCustomVars(t *testing.T) {
	dir := t.TempDir()
	outputDir := filepath.Join(dir, "strm")

	g := NewGenerator()
	fi := FileInfo{
		RelPath: "video.mp4",
		Name:    "video.mp4",
	}

	vars := map[string]string{"user": "admin", "host": "nas.local"}
	tmpl := "http://{host}/media/{user}/{relative_path}"
	expected := "http://nas.local/media/admin/video.mp4"

	err := g.Generate(fi, tmpl, vars, outputDir)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	strmPath := filepath.Join(outputDir, "video.mp4.strm")
	data, _ := os.ReadFile(strmPath)
	if string(data) != expected {
		t.Errorf("got %q, want %q", string(data), expected)
	}
}
