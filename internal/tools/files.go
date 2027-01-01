package tools

import (
	"os"
	"path/filepath"
)

// NormalizePath normalizes path for the current operating system.
func NormalizePath(path string) string {
	return filepath.Clean(filepath.FromSlash(path))
}

// Exists checks whether a file or directory exists.
func Exists(path string) bool {
	_, err := os.Stat(NormalizePath(path))
	return err == nil
}

// HasPermissions checks whether file permissions match the requested mask.
func HasPermissions(path string, mask os.FileMode) bool {
	info, err := os.Stat(NormalizePath(path))
	if err != nil {
		return false
	}

	return info.Mode().Perm()&mask == mask
}

func HasMode(path string, mask os.FileMode) bool {
	info, err := os.Stat(NormalizePath(path))
	if err != nil {
		return false
	}

	return info.Mode().Perm()&mask == 0
}
