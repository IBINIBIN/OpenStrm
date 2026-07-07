package engine

import (
	"database/sql"
	"os"
	"path/filepath"
)

type Index struct {
	db *sql.DB
}

func NewIndex(db *sql.DB) *Index {
	return &Index{db: db}
}

func (ix *Index) IsProcessed(taskID int64, fi FileInfo) bool {
	var id int64
	err := ix.db.QueryRow(
		"SELECT id FROM file_index WHERE task_id=? AND source_path=? AND file_hash=? AND file_size=?",
		taskID, fi.RelPath, fi.Hash, fi.Size,
	).Scan(&id)
	return err == nil
}

func (ix *Index) Mark(taskID int64, fi FileInfo) error {
	_, err := ix.db.Exec(
		`INSERT OR REPLACE INTO file_index (task_id, file_hash, source_path, file_size, mod_time)
		 VALUES (?, ?, ?, ?, datetime(?))`,
		taskID, fi.Hash, fi.RelPath, fi.Size, fi.ModTime.Format("2006-01-02 15:04:05"),
	)
	return err
}

func (ix *Index) CleanOrphans(taskID int64, outputDir string, keepRelPaths map[string]bool) (int, error) {
	rows, err := ix.db.Query(
		"SELECT source_path FROM file_index WHERE task_id = ?",
		taskID,
	)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var toDelete []string
	for rows.Next() {
		var relPath string
		if err := rows.Scan(&relPath); err != nil {
			return 0, err
		}
		if !keepRelPaths[relPath] {
			toDelete = append(toDelete, relPath)
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	deleted := 0
	for _, relPath := range toDelete {
		strmPath := filepath.Join(outputDir, relPath+".strm")

		// 删除 strm 文件；文件不存在不视为错误
		if err := os.Remove(strmPath); err != nil && !os.IsNotExist(err) {
			continue
		}

		// 删除索引记录
		_, err := ix.db.Exec(
			"DELETE FROM file_index WHERE task_id=? AND source_path=?",
			taskID, relPath,
		)
		if err != nil {
			return deleted, err
		}
		deleted++
	}

	return deleted, nil
}

func (ix *Index) getOrphans(taskID int64, keepRelPaths map[string]bool) ([]string, error) {
	rows, err := ix.db.Query(
		"SELECT source_path FROM file_index WHERE task_id = ?", taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orphans []string
	for rows.Next() {
		var relPath string
		if err := rows.Scan(&relPath); err != nil {
			return nil, err
		}
		if !keepRelPaths[relPath] {
			orphans = append(orphans, relPath)
		}
	}
	return orphans, rows.Err()
}

func (ix *Index) remove(taskID int64, relPath string) {
	ix.db.Exec(
		"DELETE FROM file_index WHERE task_id=? AND source_path=?",
		taskID, relPath,
	)
}
