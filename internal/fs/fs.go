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

	// Ensure absPath is within absRoot
	// We add a separator to ensure we don't match /root-sibling as inside /root
	cleanRoot := filepath.Clean(absRoot)
	if !strings.HasPrefix(absPath, cleanRoot+string(os.PathSeparator)) && absPath != cleanRoot {
		return "", fmt.Errorf("path %s is outside project root %s", path, root)
	}

	return absPath, nil
}

// RelPath returns the path relative to root.
func RelPath(root, absPath string) (string, error) {
	return filepath.Rel(root, absPath)
}
