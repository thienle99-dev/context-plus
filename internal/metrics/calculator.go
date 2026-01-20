package metrics

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/context-plus/server/internal/store"
)

type CodeMetrics struct {
	FilePath             string
	TotalLines           int
	CodeLines            int
	CommentLines         int
	FunctionCount        int
	StructCount          int
	InterfaceCount       int
	CyclomaticComplexity int
	AverageComplexity    float64
}

type FunctionMetrics struct {
	Name                 string
	Lines                int
	CyclomaticComplexity int
	Parameters           int
	Returns              int
}

type MetricsCalculator struct {
	store *store.Store
}

func NewMetricsCalculator(s *store.Store) *MetricsCalculator {
	return &MetricsCalculator{store: s}
}

// CalculateFileMetrics computes metrics for a file
func (m *MetricsCalculator) CalculateFileMetrics(filePath string, content []byte) (*CodeMetrics, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filePath, content, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	metrics := &CodeMetrics{
		FilePath: filePath,
	}

	// Count lines
	lines := fset.File(f.Pos())
	metrics.TotalLines = lines.LineCount()

	// Count comments
	commentLines := 0
	for _, cg := range f.Comments {
		start := fset.Position(cg.Pos()).Line
		end := fset.Position(cg.End()).Line
		commentLines += (end - start + 1)
	}
	metrics.CommentLines = commentLines
	metrics.CodeLines = metrics.TotalLines - commentLines

	// Count declarations and complexity
	totalComplexity := 0
	functionCount := 0

	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			metrics.FunctionCount++
			functionCount++
			complexity := calculateCyclomaticComplexity(x)
			totalComplexity += complexity

		case *ast.GenDecl:
			for _, spec := range x.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					if _, isStruct := ts.Type.(*ast.StructType); isStruct {
						metrics.StructCount++
					} else if _, isInterface := ts.Type.(*ast.InterfaceType); isInterface {
						metrics.InterfaceCount++
					}
				}
			}
		}
		return true
	})

	metrics.CyclomaticComplexity = totalComplexity
	if functionCount > 0 {
		metrics.AverageComplexity = float64(totalComplexity) / float64(functionCount)
	}

	return metrics, nil
}

// CalculateFunctionMetrics computes metrics for individual functions
func (m *MetricsCalculator) CalculateFunctionMetrics(filePath string, content []byte) ([]FunctionMetrics, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filePath, content, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var functions []FunctionMetrics

	ast.Inspect(f, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok {
			start := fset.Position(fn.Pos()).Line
			end := fset.Position(fn.End()).Line

			params := 0
			if fn.Type.Params != nil {
				params = fn.Type.Params.NumFields()
			}

			returns := 0
			if fn.Type.Results != nil {
				returns = fn.Type.Results.NumFields()
			}

			functions = append(functions, FunctionMetrics{
				Name:                 fn.Name.Name,
				Lines:                end - start + 1,
				CyclomaticComplexity: calculateCyclomaticComplexity(fn),
				Parameters:           params,
				Returns:              returns,
			})
		}
		return true
	})

	return functions, nil
}

// calculateCyclomaticComplexity computes cyclomatic complexity for a function
func calculateCyclomaticComplexity(fn *ast.FuncDecl) int {
	complexity := 1 // Base complexity

	ast.Inspect(fn, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IfStmt:
			complexity++
		case *ast.ForStmt, *ast.RangeStmt:
			complexity++
		case *ast.CaseClause:
			complexity++
		case *ast.CommClause:
			complexity++
		case *ast.BinaryExpr:
			// Count && and || as decision points
			if x.Op == token.LAND || x.Op == token.LOR {
				complexity++
			}
		}
		return true
	})

	return complexity
}

// GetProjectMetrics aggregates metrics for the entire project
func (m *MetricsCalculator) GetProjectMetrics(ctx context.Context) (map[string]interface{}, error) {
	files, err := m.store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	totalFiles := len(files)
	totalLOC := 0
	totalComplexity := 0
	languageCount := make(map[string]int)

	for _, file := range files {
		totalLOC += file.LOC
		totalComplexity += file.Complexity
		languageCount[file.Language]++
	}

	avgComplexity := 0.0
	if totalFiles > 0 {
		avgComplexity = float64(totalComplexity) / float64(totalFiles)
	}

	return map[string]interface{}{
		"total_files":        totalFiles,
		"total_loc":          totalLOC,
		"total_complexity":   totalComplexity,
		"average_complexity": avgComplexity,
		"languages":          languageCount,
	}, nil
}
