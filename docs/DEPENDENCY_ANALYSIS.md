# Import Graph & Dependency Analysis Implementation

Successfully implemented comprehensive dependency analysis features for Context Plus, enabling visualization of package dependencies, circular dependency detection, unused import analysis, and impact assessment.

## Implementation Summary

### New Files Created

1. **`internal/analysis/dependency.go`** - Core dependency analysis logic
2. **`internal/tools/dependency_handlers.go`** - MCP tool handlers
3. **`internal/analysis/dependency_test.go`** - Unit tests

### Modified Files

1. **`internal/tools/handlers.go`** - Registered new tools
2. **`README.md`** - Added documentation for new tools
3. **`task.md`** - Marked tasks as complete

---

## Features Implemented

### 1. Import Graph Visualization (`get_import_graph`)

**Purpose:** Build and visualize the complete dependency graph of a project.

**Functionality:**

- Extracts import relationships from all code files
- Builds directed graph with nodes (files) and edges (imports)
- Tracks both imports and imported-by relationships
- Supports Go, TypeScript, JavaScript, Python, and other languages

**Data Structure:**

```go
type DependencyGraph struct {
    Nodes map[string]*ImportNode  // File path -> Import node
    Edges []DependencyEdge        // Import relationships
}

type ImportNode struct {
    FilePath    string
    Imports     []string  // Files this file imports
    ImportedBy  []string  // Files that import this file
    PackageName string
}
```

**Usage:**

```json
{
  "tool": "get_import_graph",
  "arguments": {
    "project_id": "my-project"
  }
}
```

---

### 2. Circular Dependency Detection (`detect_circular_dependencies`)

**Purpose:** Identify circular import cycles that can cause compilation issues.

**Algorithm:** Depth-First Search (DFS) with recursion stack tracking

- Maintains visited set and recursion stack
- Detects back edges indicating cycles
- Returns complete cycle paths

**Functionality:**

- Detects all circular dependencies in the project
- Returns the complete cycle path for each circular dependency
- Identifies the type of cycle (import-based)

**Output:**

```json
{
  "found": true,
  "count": 2,
  "cycles": [
    {
      "cycle": ["a.go", "b.go", "c.go", "a.go"],
      "type": "import"
    }
  ]
}
```

**Usage:**

```json
{
  "tool": "detect_circular_dependencies",
  "arguments": {
    "project_id": "my-project"
  }
}
```

---

### 3. Unused Import Analysis (`analyze_unused_imports`)

**Purpose:** Find imports that are declared but never used in the code.

**Functionality:**

- Extracts all imports from a file
- Analyzes symbol references to determine which imports are actually used
- Identifies imports that have no references in the file
- Helps clean up dead code and reduce dependencies

**Output:**

```json
{
  "file_path": "internal/parser/go_parser.go",
  "unused_count": 2,
  "unused_imports": [
    {
      "file_path": "internal/parser/go_parser.go",
      "import_path": "fmt",
      "line": 5
    }
  ]
}
```

**Usage:**

```json
{
  "tool": "analyze_unused_imports",
  "arguments": {
    "project_id": "my-project",
    "file_path": "internal/parser/go_parser.go"
  }
}
```

---

### 4. Dependency Impact Analysis (`get_dependency_impact`)

**Purpose:** Assess the impact of removing a package or dependency.

**Functionality:**

- Identifies direct users (files that directly import the package)
- Identifies indirect users (files that depend on direct users)
- Calculates total impact (direct + indirect)
- Helps make informed decisions about refactoring or removing code

**Algorithm:**

- Build dependency graph
- Find all direct importers of the package
- Recursively find indirect dependents (up to depth 10)
- Calculate total impact

**Output:**

```json
{
  "package_path": "internal/parser",
  "total_impact": 15,
  "direct_users": 5,
  "indirect_users": 10,
  "details": {
    "package_path": "internal/parser",
    "direct_users": ["internal/indexer/indexer.go", ...],
    "indirect_users": ["cmd/server/main.go", ...],
    "total_impact": 15,
    "critical_paths": []
  }
}
```

**Usage:**

```json
{
  "tool": "get_dependency_impact",
  "arguments": {
    "project_id": "my-project",
    "package_path": "internal/parser"
  }
}
```

---

## Technical Implementation Details

### Graph Building

The import graph is built by:

1. Listing all files in the project
2. Filtering to code files only (.go, .ts, .js, .py, etc.)
3. Extracting import statements from symbol references
4. Building bidirectional relationships (imports and imported-by)

### Import Extraction

Imports are extracted from the symbol references table:

- Queries references with `kind = "import"`
- Extracts target file paths
- Deduplicates import paths

### Circular Dependency Detection

Uses classic DFS cycle detection:

```go
func dfs(node string) bool {
    visited[node] = true
    recStack[node] = true
    path = append(path, node)

    for _, neighbor := range node.Imports {
        if !visited[neighbor] {
            if dfs(neighbor) { return true }
        } else if recStack[neighbor] {
            // Cycle detected!
            return true
        }
    }

    recStack[node] = false
    return false
}
```

### Package Path Extraction

Intelligently extracts package names from file paths:

- Looks for standard directories: `internal/`, `pkg/`, `src/`
- Extracts the subdirectory name as the package
- Falls back to directory name for simple structures

---

## Testing

### Unit Tests

Created `dependency_test.go` with tests for:

- ✅ Circular dependency detection algorithm
- ✅ Package path extraction
- ✅ Code file detection
- 🔄 Integration tests (marked as skip, require database)

**Run tests:**

```bash
go test ./internal/analysis -v -run TestCircularDependency
go test ./internal/analysis -v -run TestExtractPackagePath
go test ./internal/analysis -v -run TestIsCodeFile
```

---

## Use Cases

### 1. Refactoring Safety

Before removing a package:

```json
{
  "tool": "get_dependency_impact",
  "arguments": {
    "project_id": "my-app",
    "package_path": "internal/old-feature"
  }
}
```

This shows exactly what will break if you remove the package.

### 2. Code Cleanup

Find and remove unused imports:

```json
{
  "tool": "analyze_unused_imports",
  "arguments": {
    "project_id": "my-app",
    "file_path": "internal/service/handler.go"
  }
}
```

### 3. Architecture Review

Visualize the entire dependency structure:

```json
{
  "tool": "get_import_graph",
  "arguments": {
    "project_id": "my-app"
  }
}
```

### 4. Debugging Build Issues

Find circular dependencies causing compilation errors:

```json
{
  "tool": "detect_circular_dependencies",
  "arguments": {
    "project_id": "my-app"
  }
}
```

---

## Integration with Existing Features

The dependency analysis integrates seamlessly with existing Context Plus features:

- **Symbol References:** Uses the symbol references table to track imports
- **File Indexing:** Works with the existing file indexing system
- **Multi-Language Support:** Supports all indexed languages (Go, TS, JS, Python)
- **MCP Tools:** Follows the same tool pattern as other analysis tools

---

## Limitations & Future Enhancements

### Current Limitations

1. **Import Extraction:** Currently relies on symbol references; may miss some edge cases
2. **Package Resolution:** Simple package path extraction; could be enhanced for complex monorepos
3. **Transitive Dependencies:** Indirect dependency tracking limited to depth 10

### Future Enhancements

- **Visual Graph Rendering:** Generate visual dependency graphs (D3.js, Graphviz)
- **Dependency Metrics:** Calculate coupling metrics, stability metrics
- **Smart Suggestions:** Recommend refactoring opportunities based on dependency patterns
- **External Dependencies:** Track npm/go.mod dependencies in addition to internal imports
- **Dependency Trends:** Track how dependencies change over time

---

## Summary

✅ **Completed:**

- Implemented `get_import_graph` tool
- Implemented `detect_circular_dependencies` tool
- Implemented `analyze_unused_imports` tool
- Implemented `get_dependency_impact` tool
- Built directed graph of package relationships
- Implemented DFS-based cycle detection algorithm
- Created comprehensive tests
- Updated documentation

🎯 **Impact:**

- Enables better code organization and architecture decisions
- Helps prevent circular dependency issues
- Facilitates safe refactoring
- Improves code quality through unused import cleanup
- Provides visibility into project structure

📊 **Stats:**

- 4 new MCP tools
- ~300 lines of core analysis logic
- ~200 lines of tool handlers
- ~100 lines of tests
- Full documentation
