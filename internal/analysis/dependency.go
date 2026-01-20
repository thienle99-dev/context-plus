package analysis

import (
	"context"
	"path/filepath"
	"strings"
)

type ImportNode struct {
	FilePath    string   `json:"file_path"`
	Imports     []string `json:"imports"`
	ImportedBy  []string `json:"imported_by"`
	PackageName string   `json:"package_name,omitempty"`
}

type DependencyGraph struct {
	Nodes map[string]*ImportNode `json:"nodes"`
	Edges []DependencyEdge       `json:"edges"`
}

type DependencyEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"`
}

type CircularDependency struct {
	Cycle []string `json:"cycle"`
	Type  string   `json:"type"`
}

type UnusedImport struct {
	FilePath   string `json:"file_path"`
	ImportPath string `json:"import_path"`
	Line       int    `json:"line"`
}

type DependencyImpact struct {
	PackagePath   string   `json:"package_path"`
	DirectUsers   []string `json:"direct_users"`
	IndirectUsers []string `json:"indirect_users"`
	TotalImpact   int      `json:"total_impact"`
	CriticalPaths []string `json:"critical_paths"`
}

func (gb *GraphBuilder) GetImportGraph(ctx context.Context, projectRoot string) (*DependencyGraph, error) {
	files, err := gb.store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	graph := &DependencyGraph{
		Nodes: make(map[string]*ImportNode),
		Edges: []DependencyEdge{},
	}

	for _, file := range files {
		if !isCodeFile(file.Path) {
			continue
		}

		node := &ImportNode{
			FilePath:   file.Path,
			Imports:    []string{},
			ImportedBy: []string{},
		}

		imports, err := gb.extractImports(ctx, file.Path)
		if err == nil {
			node.Imports = imports
			for _, imp := range imports {
				graph.Edges = append(graph.Edges, DependencyEdge{
					From: file.Path,
					To:   imp,
					Type: "import",
				})
			}
		}

		graph.Nodes[file.Path] = node
	}

	for _, edge := range graph.Edges {
		if node, exists := graph.Nodes[edge.To]; exists {
			node.ImportedBy = append(node.ImportedBy, edge.From)
		}
	}

	return graph, nil
}

func (gb *GraphBuilder) extractImports(ctx context.Context, filePath string) ([]string, error) {
	refs, err := gb.store.GetAllReferencesToSymbol(ctx, "")
	if err != nil {
		return nil, err
	}

	imports := make(map[string]bool)

	for _, ref := range refs {
		if ref.Reference.Kind == "import" && ref.Reference.FilePath == filePath {
			importPath := ref.TargetSymbol.FilePath
			if importPath != "" {
				imports[importPath] = true
			}
		}
	}

	result := []string{}
	for imp := range imports {
		result = append(result, imp)
	}

	return result, nil
}

func (gb *GraphBuilder) DetectCircularDependencies(ctx context.Context, projectRoot string) ([]CircularDependency, error) {
	graph, err := gb.GetImportGraph(ctx, projectRoot)
	if err != nil {
		return nil, err
	}

	var cycles []CircularDependency
	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	path := []string{}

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
					cycleStart := -1
					for i, p := range path {
						if p == neighbor {
							cycleStart = i
							break
						}
					}
					if cycleStart >= 0 {
						cycle := append([]string{}, path[cycleStart:]...)
						cycle = append(cycle, neighbor)
						cycles = append(cycles, CircularDependency{
							Cycle: cycle,
							Type:  "import",
						})
					}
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

	return cycles, nil
}

func (gb *GraphBuilder) AnalyzeUnusedImports(ctx context.Context, filePath string) ([]UnusedImport, error) {
	imports, err := gb.extractImports(ctx, filePath)
	if err != nil {
		return nil, err
	}

	symbols, err := gb.store.GetSymbolsByFile(ctx, filePath)
	if err != nil {
		return nil, err
	}

	usedImports := make(map[string]bool)

	for _, sym := range symbols {
		refs, err := gb.store.GetReferencesFrom(ctx, sym.ID)
		if err != nil {
			continue
		}

		for _, ref := range refs {
			targetSym, err := gb.store.GetSymbolByID(ctx, ref.TargetSymbolID)
			if err != nil {
				continue
			}
			usedImports[targetSym.FilePath] = true
		}
	}

	var unused []UnusedImport
	for _, imp := range imports {
		if !usedImports[imp] {
			unused = append(unused, UnusedImport{
				FilePath:   filePath,
				ImportPath: imp,
				Line:       0,
			})
		}
	}

	return unused, nil
}

func (gb *GraphBuilder) GetDependencyImpact(ctx context.Context, packagePath string) (*DependencyImpact, error) {
	graph, err := gb.GetImportGraph(ctx, "")
	if err != nil {
		return nil, err
	}

	impact := &DependencyImpact{
		PackagePath:   packagePath,
		DirectUsers:   []string{},
		IndirectUsers: []string{},
		CriticalPaths: []string{},
	}

	directUsers := make(map[string]bool)
	for filePath, node := range graph.Nodes {
		for _, imp := range node.Imports {
			if strings.Contains(imp, packagePath) || imp == packagePath {
				directUsers[filePath] = true
				impact.DirectUsers = append(impact.DirectUsers, filePath)
			}
		}
	}

	indirectUsers := make(map[string]bool)
	var findIndirect func(file string, depth int)
	findIndirect = func(file string, depth int) {
		if depth > 10 {
			return
		}

		for filePath, node := range graph.Nodes {
			for _, imp := range node.Imports {
				if imp == file && !directUsers[filePath] && !indirectUsers[filePath] {
					indirectUsers[filePath] = true
					impact.IndirectUsers = append(impact.IndirectUsers, filePath)
					findIndirect(filePath, depth+1)
				}
			}
		}
	}

	for user := range directUsers {
		findIndirect(user, 0)
	}

	impact.TotalImpact = len(directUsers) + len(indirectUsers)

	return impact, nil
}

func (gb *GraphBuilder) GetPackageDependencies(ctx context.Context, packagePath string) ([]string, error) {
	files, err := gb.store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	dependencies := make(map[string]bool)

	for _, file := range files {
		if !strings.HasPrefix(file.Path, packagePath) {
			continue
		}

		imports, err := gb.extractImports(ctx, file.Path)
		if err != nil {
			continue
		}

		for _, imp := range imports {
			pkg := extractPackagePath(imp)
			if pkg != packagePath && pkg != "" {
				dependencies[pkg] = true
			}
		}
	}

	result := []string{}
	for dep := range dependencies {
		result = append(result, dep)
	}

	return result, nil
}

func isCodeFile(path string) bool {
	ext := filepath.Ext(path)
	codeExts := map[string]bool{
		".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true,
		".py": true, ".java": true, ".cpp": true, ".c": true, ".h": true,
	}
	return codeExts[ext]
}

func extractPackagePath(filePath string) string {
	dir := filepath.Dir(filePath)
	if dir == "." || dir == "/" || dir == string(filepath.Separator) {
		return ""
	}

	parts := strings.Split(dir, string(filepath.Separator))

	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] == "internal" || parts[i] == "pkg" || parts[i] == "src" {
			if i+1 < len(parts) {
				return strings.Join(parts[i+1:], "/")
			}
		}
	}

	if len(parts) > 0 && parts[0] != "." {
		return parts[len(parts)-1]
	}

	return ""
}
