package engine

import (
	"os"
	"path/filepath"
	"strings"
)

type SyncDel struct {
	index *Index
}

func NewSyncDel(index *Index) *SyncDel {
	return &SyncDel{index: index}
}

func (sd *SyncDel) Clean(taskID int64, outputDir string, keepRelPaths map[string]bool) ([]string, error) {
	orphans, err := sd.index.getOrphans(taskID, keepRelPaths)
	if err != nil {
		return nil, err
	}

	var deleted []string
	for _, relPath := range orphans {
		// 删除 strm 文件
		strmPath := filepath.Join(outputDir, relPath+".strm")
		os.Remove(strmPath)

		// 删除同名配套文件
		baseDir := filepath.Dir(strmPath)
		mediaName := strings.TrimSuffix(filepath.Base(strmPath), ".strm")     // "old.mp4"
		baseName := strings.TrimSuffix(mediaName, filepath.Ext(mediaName))    // "old"
		entries, _ := os.ReadDir(baseDir)
		for _, e := range entries {
			if !e.IsDir() && strings.HasPrefix(e.Name(), baseName+".") && !strings.HasSuffix(e.Name(), ".strm") {
				os.Remove(filepath.Join(baseDir, e.Name()))
			}
		}

		// 从索引中删除
		sd.index.remove(taskID, relPath)
		deleted = append(deleted, relPath)
	}

	return deleted, nil
}
