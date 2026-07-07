package engine

import (
	"os"
	"path/filepath"
	"strings"
)

type Generator struct{}

func NewGenerator() *Generator {
	return &Generator{}
}

func (g *Generator) Generate(fi FileInfo, template string, vars map[string]string, outputDir string) error {
	// 构建变量 map
	m := make(map[string]string)
	for k, v := range vars {
		m[k] = v
	}
	m["relative_path"] = fi.RelPath
	m["filename"] = fi.Name
	m["name"] = strings.TrimSuffix(fi.Name, filepath.Ext(fi.Name))
	m["ext"] = filepath.Ext(fi.Name)

	content := template
	for k, v := range m {
		content = strings.ReplaceAll(content, "{"+k+"}", v)
	}

	targetPath := filepath.Join(outputDir, fi.RelPath+".strm")
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}
	return os.WriteFile(targetPath, []byte(content), 0644)
}
