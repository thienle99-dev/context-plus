package fs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// NormalizePath ensures the path is absolute and within the root directory.
// It returns the absolute path on disk, and errors if the path escapes root.
func NormalizePath(root, path string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("invalid root path: %w", err)
	}

	// Handle case where path is already absolute
	absPath := path
	if !filepath.IsAbs(path) {
		absPath = filepath.Join(absRoot, path)
	} else {
		// Clean it anyway
		absPath = filepath.Clean(absPath)
	}

	// Check if absPath is within absRoot using Rel
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil {
		return "", fmt.Errorf("failed to calculate relative path: %w", err)
	}

	// If relative path starts with ".." it means it's outside
	// Note: on Windows, Rel might return error if on different drives, which is good.
	// Also ensure we don't allow just ".." as a name if it somehow happens (unlikely with Clean)
	if strings.HasPrefix(rel, "..") || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path %s is outside project root %s", path, root)
	}

	return absPath, nil
}

// RelPath returns the path relative to root.
func RelPath(root, absPath string) (string, error) {
	return filepath.Rel(root, absPath)
}

// SplitLines splits a string into lines, handling various line endings.
func SplitLines(s string) []string {
	// Normalize \r\n to \n, then split
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

// JoinLines joins lines with newline characters.
func JoinLines(lines []string) string {
	return strings.Join(lines, "\n")
}
