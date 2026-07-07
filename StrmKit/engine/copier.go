package engine

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Copier struct{}

func NewCopier() *Copier {
	return &Copier{}
}

func (c *Copier) Copy(fi FileInfo, companionExts []string, outputDir string) error {
	baseName := strings.TrimSuffix(fi.Name, filepath.Ext(fi.Name))
	srcDir := filepath.Dir(fi.AbsPath)

	for _, ext := range companionExts {
		srcPath := filepath.Join(srcDir, baseName+ext)
		if _, err := os.Stat(srcPath); os.IsNotExist(err) {
			continue
		}

		relDir := filepath.Dir(fi.RelPath)
		dstPath := filepath.Join(outputDir, relDir, baseName+ext)

		if err := copyFile(srcPath, dstPath); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}
