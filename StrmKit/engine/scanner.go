package engine

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const hashReadLimit = 1 << 20 // 1MB

// FileInfo represents a scanned file with metadata and a content-based hash.
// Hash is the first 16 hex characters of the SHA-256 of the file's first 1 MB.
type FileInfo struct {
	AbsPath string
	RelPath string
	Name    string
	Size    int64
	ModTime time.Time
	Hash    string
	IsMedia bool
}

// Scanner walks a directory tree and emits FileInfo values via a channel.
type Scanner struct{}

func NewScanner() *Scanner {
	return &Scanner{}
}

// Scan recursively walks root and sends a FileInfo for every file (directories
// are skipped). It returns two channels: files receives FileInfo values, and
// errs receives at most one error if the walk itself fails.
func (s *Scanner) Scan(root string) (<-chan FileInfo, <-chan error) {
	files := make(chan FileInfo)
	errs := make(chan error, 1)

	go func() {
		defer close(files)
		defer close(errs)

		err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}

			info, err := d.Info()
			if err != nil {
				return nil // skip unreadable files
			}

			relPath, _ := filepath.Rel(root, path)
			hash := computeHash(path)

			files <- FileInfo{
				AbsPath: path,
				RelPath: filepath.ToSlash(relPath),
				Name:    d.Name(),
				Size:    info.Size(),
				ModTime: info.ModTime(),
				Hash:    hash,
				IsMedia: false, // set by filter module
			}
			return nil
		})

		if err != nil {
			errs <- err
		}
	}()

	return files, errs
}

// computeHash reads up to hashReadLimit bytes from path and returns the first
// 16 hex characters of the SHA-256 digest.
func computeHash(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	h := sha256.New()
	_, err = io.CopyN(h, f, hashReadLimit)
	if err != nil && err != io.EOF {
		return ""
	}

	return fmt.Sprintf("%x", h.Sum(nil)[:8])
}
