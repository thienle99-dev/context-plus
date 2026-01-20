package optimization

import (
	"context"
	"strconv"
	"strings"

	"github.com/context-plus/server/internal/store"
)

type Summarizer struct {
	store *store.Store
}

func NewSummarizer(s *store.Store) *Summarizer {
	return &Summarizer{store: s}
}

type CodeSummary struct {
	FilePath    string          `json:"file_path"`
	Summary     string          `json:"summary"`
	Symbols     []SymbolSummary `json:"symbols"`
	Imports     []string        `json:"imports"`
	LineCount   int             `json:"line_count"`
	SymbolCount int             `json:"symbol_count"`
}

type SymbolSummary struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Signature string `json:"signature"`
	Doc       string `json:"doc,omitempty"`
}

type CodebaseSummary struct {
	RootPath   string                 `json:"root_path"`
	FileCount  int                    `json:"file_count"`
	TotalLines int                    `json:"total_lines"`
	Files      map[string]CodeSummary `json:"files"`
	Structure  string                 `json:"structure"`
}

func (s *Summarizer) SummarizeFile(ctx context.Context, filePath string) (*CodeSummary, error) {
	symbols, err := s.store.GetSymbolsByFile(ctx, filePath)
	if err != nil {
		return nil, err
	}

	var symbolSummaries []SymbolSummary
	for _, sym := range symbols {
		symbolSummaries = append(symbolSummaries, SymbolSummary{
			Name:      sym.Name,
			Kind:      sym.Kind,
			Signature: sym.Signature,
			Doc:       sym.Doc,
		})
	}

	imports := s.extractImports(ctx, filePath)

	lineCount := 0
	if len(symbols) > 0 {
		for _, sym := range symbols {
			if sym.EndLine > lineCount {
				lineCount = sym.EndLine
			}
		}
	}

	summary := s.generateFileSummary(filePath, symbolSummaries)

	return &CodeSummary{
		FilePath:    filePath,
		Summary:     summary,
		Symbols:     symbolSummaries,
		Imports:     imports,
		LineCount:   lineCount,
		SymbolCount: len(symbolSummaries),
	}, nil
}

func (s *Summarizer) SummarizeCodebase(ctx context.Context, rootPath string) (*CodebaseSummary, error) {
	files, err := s.store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	fileSummaries := make(map[string]CodeSummary)
	totalLines := 0
	fileCount := 0

	for _, file := range files {
		if !strings.HasPrefix(file.Path, rootPath) && rootPath != "" {
			continue
		}

		summary, err := s.SummarizeFile(ctx, file.Path)
		if err != nil {
			continue
		}

		fileSummaries[file.Path] = *summary
		totalLines += summary.LineCount
		fileCount++
	}

	structure := s.generateStructure(fileSummaries)

	return &CodebaseSummary{
		RootPath:   rootPath,
		FileCount:  fileCount,
		TotalLines: totalLines,
		Files:      fileSummaries,
		Structure:  structure,
	}, nil
}

func (s *Summarizer) GenerateSignatureOnly(ctx context.Context, filePath string) (string, error) {
	symbols, err := s.store.GetSymbolsByFile(ctx, filePath)
	if err != nil {
		return "", err
	}

	var lines []string
	for _, sym := range symbols {
		if sym.Signature != "" {
			lines = append(lines, sym.Signature)
		} else {
			lines = append(lines, sym.Kind+" "+sym.Name)
		}
	}

	return strings.Join(lines, "\n"), nil
}

func (s *Summarizer) extractImports(ctx context.Context, filePath string) []string {
	refs, err := s.store.GetAllReferencesToSymbol(ctx, "")
	if err != nil {
		return []string{}
	}

	imports := make(map[string]bool)
	for _, ref := range refs {
		if ref.Reference.FilePath == filePath && ref.Reference.Kind == "import" {
			imports[ref.TargetSymbol.FilePath] = true
		}
	}

	result := []string{}
	for imp := range imports {
		result = append(result, imp)
	}

	return result
}

func (s *Summarizer) generateFileSummary(filePath string, symbols []SymbolSummary) string {
	var parts []string

	typeCount := 0
	funcCount := 0
	classCount := 0

	for _, sym := range symbols {
		switch sym.Kind {
		case "type", "interface", "struct":
			typeCount++
		case "function", "method":
			funcCount++
		case "class":
			classCount++
		}
	}

	if typeCount > 0 {
		parts = append(parts, formatCount(typeCount, "type"))
	}
	if funcCount > 0 {
		parts = append(parts, formatCount(funcCount, "function"))
	}
	if classCount > 0 {
		parts = append(parts, formatCount(classCount, "class"))
	}

	if len(parts) == 0 {
		return "Empty file"
	}

	return strings.Join(parts, ", ")
}

func (s *Summarizer) generateStructure(files map[string]CodeSummary) string {
	var lines []string

	for path, summary := range files {
		indent := strings.Count(path, "/")
		prefix := strings.Repeat("  ", indent)

		fileName := path
		if idx := strings.LastIndex(path, "/"); idx >= 0 {
			fileName = path[idx+1:]
		}

		line := prefix + "├── " + fileName
		if summary.SymbolCount > 0 {
			line += " (" + summary.Summary + ")"
		}

		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func formatCount(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return formatInt(count) + " " + noun + "s"
}

func formatInt(n int) string {
	return strconv.Itoa(n)
}
