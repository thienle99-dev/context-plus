package parser

import (
	"encoding/json"
	"path/filepath"

	"github.com/context-plus/server/internal/store"
)

type PackageJSON struct {
	Name            string            `json:"name"`
	Version         string            `json:"version"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

type NPMParser struct{}

func NewNPMParser() *NPMParser {
	return &NPMParser{}
}

func (p *NPMParser) CanParse(path string) bool {
	return filepath.Base(path) == "package.json"
}

func (p *NPMParser) Parse(path string, content []byte) (*ParseResult, error) {
	var pkg PackageJSON
	if err := json.Unmarshal(content, &pkg); err != nil {
		// Non-fatal, just return empty
		return &ParseResult{}, nil
	}

	var symbols []store.Symbol

	// Add package itself
	if pkg.Name != "" {
		symbols = append(symbols, store.Symbol{
			FilePath:  path,
			Name:      pkg.Name,
			Kind:      "module",
			Signature: pkg.Name + "@" + pkg.Version,
			StartLine: 1,
			EndLine:   1,
		})
	}

	// Add dependencies
	for name, version := range pkg.Dependencies {
		symbols = append(symbols, store.Symbol{
			FilePath:  path,
			Name:      name,
			Kind:      "dependency",
			Signature: name + "@" + version,
			StartLine: 1,
			EndLine:   1,
		})
	}

	for name, version := range pkg.DevDependencies {
		symbols = append(symbols, store.Symbol{
			FilePath:  path,
			Name:      name,
			Kind:      "dev_dependency",
			Signature: name + "@" + version,
			StartLine: 1,
			EndLine:   1,
		})
	}

	return &ParseResult{
		Symbols: symbols,
	}, nil
}
