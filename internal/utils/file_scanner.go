package utils

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// FileScanner handles scanning for log/text files
type FileScanner struct{}

// NewFileScanner creates a new FileScanner instance
func NewFileScanner() *FileScanner {
	return &FileScanner{}
}

// ScanDirectory scans a directory for .txt and .log files
// Returns slice of absolute file paths
func (s *FileScanner) ScanDirectory(dirPath string) ([]string, error) {
	var files []string

	// Validate directory exists
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("directory '%s' does not exist", dirPath)
	}

	// Walk directory
	err := filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Skip files with permission errors but continue scanning
			return nil
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Check for .txt or .log extension (case-insensitive)
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".txt" || ext == ".log" {
			// Get absolute path
			absPath, err := filepath.Abs(path)
			if err != nil {
				// Skip files we can't get absolute path for
				return nil
			}
			files = append(files, absPath)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error scanning directory: %w", err)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no .txt or .log files found in directory")
	}

	return files, nil
}

// GetFileSize returns the size of a file in bytes
func (s *FileScanner) GetFileSize(filePath string) (int64, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
