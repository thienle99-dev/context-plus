package analysis

import (
	"testing"
)

func TestDependencyGraph_BuildGraph(t *testing.T) {
	t.Skip("Integration test - requires database setup")
}

func TestCircularDependencyDetection(t *testing.T) {
	graph := &DependencyGraph{
		Nodes: map[string]*ImportNode{
			"a.go": {
				FilePath: "a.go",
				Imports:  []string{"b.go"},
			},
			"b.go": {
				FilePath: "b.go",
				Imports:  []string{"c.go"},
			},
			"c.go": {
				FilePath: "c.go",
				Imports:  []string{"a.go"},
			},
		},
		Edges: []DependencyEdge{
			{From: "a.go", To: "b.go", Type: "import"},
			{From: "b.go", To: "c.go", Type: "import"},
			{From: "c.go", To: "a.go", Type: "import"},
		},
	}

	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	path := []string{}
	cycleFound := false

	var dfs func(node string) bool
	dfs = func(node string) bool {
		visited[node] = true
		recStack[node] = true
		path = append(path, node)

		if graphNode, exists := graph.Nodes[node]; exists {
			for _, neighbor := range graphNode.Imports {
				if !visited[neighbor] {
					if dfs(neighbor) {
						return true
					}
				} else if recStack[neighbor] {
					cycleFound = true
					return true
				}
			}
		}

		path = path[:len(path)-1]
		recStack[node] = false
		return false
	}

	for node := range graph.Nodes {
		if !visited[node] {
			dfs(node)
		}
	}

	if !cycleFound {
		t.Error("Expected to find circular dependency in test graph")
	}
}

func TestExtractPackagePath(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"internal/parser/go_parser.go", "parser"},
		{"pkg/utils/helper.go", "utils"},
		{"src/components/Button.tsx", "components"},
		{"simple.go", ""},
	}

	for _, tt := range tests {
		result := extractPackagePath(tt.input)
		if result != tt.expected {
			t.Errorf("extractPackagePath(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestIsCodeFile(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"file.go", true},
		{"file.ts", true},
		{"file.tsx", true},
		{"file.js", true},
		{"file.jsx", true},
		{"file.py", true},
		{"file.txt", false},
		{"file.md", false},
		{"file.json", false},
	}

	for _, tt := range tests {
		result := isCodeFile(tt.path)
		if result != tt.expected {
			t.Errorf("isCodeFile(%q) = %v, want %v", tt.path, result, tt.expected)
		}
	}
}

func TestDependencyImpact_DirectUsers(t *testing.T) {
	t.Skip("Integration test - requires database setup")
}

func TestUnusedImports_Detection(t *testing.T) {
	t.Skip("Integration test - requires database setup")
}
