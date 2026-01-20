package analysis

import (
	"context"
	"path/filepath"
	"strings"
)

type ArchitectureMap struct {
	Directories map[string]DirectoryInfo
}

type DirectoryInfo struct {
	Path        string
	Description string
	FileCount   int
	Languages   map[string]int
}

func (g *GraphBuilder) GetArchitectureMap(ctx context.Context, rootPath string) (*ArchitectureMap, error) {
	files, err := g.store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	dirMap := make(map[string]*DirectoryInfo)

	for _, file := range files {
		dir := filepath.Dir(file.Path)
		if dir == "." {
			dir = "root"
		}

		if _, exists := dirMap[dir]; !exists {
			dirMap[dir] = &DirectoryInfo{
				Path:      dir,
				FileCount: 0,
				Languages: make(map[string]int),
			}
		}

		dirMap[dir].FileCount++
		if file.Language != "" {
			dirMap[dir].Languages[file.Language]++
		}
	}

	// Infer descriptions based on common patterns
	for dir, info := range dirMap {
		info.Description = inferDirectoryPurpose(dir)
	}

	result := &ArchitectureMap{
		Directories: make(map[string]DirectoryInfo),
	}

	for dir, info := range dirMap {
		result.Directories[dir] = *info
	}

	return result, nil
}

func inferDirectoryPurpose(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")

	for _, part := range parts {
		switch part {
		case "cmd":
			return "Application entrypoints and CLI commands"
		case "internal":
			return "Private application code"
		case "pkg":
			return "Public library code"
		case "api":
			return "API definitions and handlers"
		case "models":
			return "Data models and schemas"
		case "store", "storage", "db", "database":
			return "Data persistence layer"
		case "service", "services":
			return "Business logic layer"
		case "handler", "handlers", "controller", "controllers":
			return "Request handlers and controllers"
		case "middleware":
			return "HTTP middleware"
		case "util", "utils", "helpers":
			return "Utility functions and helpers"
		case "config":
			return "Configuration management"
		case "test", "tests":
			return "Test files"
		case "docs":
			return "Documentation"
		case "scripts":
			return "Build and utility scripts"
		case "tools":
			return "Development and build tools"
		case "vendor":
			return "Third-party dependencies"
		}
	}

	return "Application code"
}
