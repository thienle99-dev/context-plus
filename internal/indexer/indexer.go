package indexer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/context-plus/server/internal/fs"
	"github.com/context-plus/server/internal/parser"
	"github.com/context-plus/server/internal/store"
)

type Indexer struct {
	store    *store.Store
	rootPath string
}

func NewIndexer(s *store.Store, root string) *Indexer {
	return &Indexer{
		store:    s,
		rootPath: root,
	}
}

// InitIndex rebuilds the index from scratch if force is true.
func (i *Indexer) InitIndex(force bool) (int, int64, error) {
	start := time.Now()
	// TODO: Handle force (delete all) - for now assuming incremental or empty DB handled by store upserts.
	// In a real Init with force=true, we might truncate tables.

	count := 0
	err := filepath.WalkDir(i.rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if shouldIgnoreDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !shouldIndexFile(d.Name()) {
			return nil
		}

		// Process file
		if err := i.indexFile(path); err != nil {
			fmt.Printf("Error indexing %s: %v\n", path, err)
			return nil // Continue
		}
		count++
		return nil
	})

	return count, time.Since(start).Milliseconds(), err
}

// RefreshIndex walks the directory to update modified files and detects deleted files.
func (i *Indexer) RefreshIndex() (int, int, int, error) {
	// 1. Update/Add existing files
	// InitIndex already does "if hash same -> skip", so we can reuse it for the walk.
	// But we need to track what we visited to detect deletions.

	knownFiles, err := i.store.ListFiles()
	if err != nil {
		return 0, 0, 0, err
	}
	knownMap := make(map[string]bool)
	for _, f := range knownFiles {
		knownMap[f.Path] = true
	}

	visited := make(map[string]bool)

	added := 0
	updated := 0

	err = filepath.WalkDir(i.rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if shouldIgnoreDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !shouldIndexFile(d.Name()) {
			return nil
		}

		relPath, _ := fs.RelPath(i.rootPath, path)
		visited[relPath] = true

		if !knownMap[relPath] {
			added++
		} else {
			// potentially updated, we'll see if hash changes in indexFile
			// optimization: we could check modtime here before reading file
		}

		// indexFile checks hash and only updates if changed
		if err := i.indexFile(path); err != nil {
			return nil
		}
		// logic for counting 'updated' is tricky inside indexFile without return,
		// but for now we trust the store ops.
		return nil
	})

	if err != nil {
		return 0, 0, 0, err
	}

	// 2. Detect deleted
	deleted := 0
	for path := range knownMap {
		if !visited[path] {
			if err := i.store.DeleteFile(path); err != nil {
				return 0, 0, 0, err
			}
			deleted++
		}
	}

	return added, updated, deleted, nil
}

// UpdateFile indexes a single file (for watcher)
func (i *Indexer) UpdateFile(absPath string) error {
	return i.indexFile(absPath)
}

// RemoveFile removes a file from the index (for watcher)
func (i *Indexer) RemoveFile(absPath string) error {
	relPath, err := fs.RelPath(i.rootPath, absPath)
	if err != nil {
		return err
	}
	return i.store.DeleteFile(relPath)
}

func (i *Indexer) indexFile(absPath string) error {
	// Calculate hash
	hash, size, err := getFileHash(absPath)
	if err != nil {
		return err
	}

	relPath, _ := fs.RelPath(i.rootPath, absPath)

	// Check if changed
	existing, found, err := i.store.GetFile(relPath)
	if err != nil {
		return err
	}
	if found && existing.Hash == hash {
		return nil // No change
	}

	// Read content
	content, err := os.ReadFile(absPath)
	if err != nil {
		return err
	}

	// Chunking
	chunks := i.chunkFile(relPath, string(content))

	// Update DB
	meta := store.FileMeta{
		Path:     relPath,
		Hash:     hash,
		Size:     size,
		ModTime:  time.Now().Unix(),
		Language: detectLanguage(relPath),
		LOC:      len(strings.Split(string(content), "\n")),
	}

	if err := i.store.UpsertFile(meta); err != nil {
		return err
	}
	if err := i.store.ReplaceChunks(relPath, chunks); err != nil {
		return err
	}

	if err := i.store.ReplaceChunks(relPath, chunks); err != nil {
		return err
	}

	// Index Symbols
	if err := i.indexSymbols(relPath, content); err != nil {
		fmt.Printf("Symbol indexing failed for %s: %v\n", relPath, err)
		// Non-fatal, continue
	}

	return nil
}

func (i *Indexer) indexSymbols(relPath string, content []byte) error {
	var p parser.LanguageParser

	ext := filepath.Ext(relPath)
	switch ext {
	case ".go":
		p = parser.NewGoParser()
	case ".ts":
		p = parser.NewTypeScriptParser()
	case ".tsx":
		p = parser.NewTSXParser()
	case ".js":
		p = parser.NewJavaScriptParser()
	case ".jsx":
		p = parser.NewJSXParser()
	case ".json":
		if filepath.Base(relPath) == "package.json" {
			p = parser.NewNPMParser()
		}
	}

	if p == nil {
		return nil
	}

	res, err := p.Parse(relPath, content)
	if err != nil {
		return err
	}

	if err := i.store.DeleteSymbols(relPath); err != nil {
		return err
	}

	symbolMap := make(map[string]int64)
	for _, sym := range res.Symbols {
		id, err := i.store.InsertSymbol(sym)
		if err != nil {
			return err
		}
		symbolMap[sym.Name] = id
	}

	for _, ref := range res.References {
		sourceID, sourceExists := symbolMap[ref.SourceSymbolName]
		if !sourceExists {
			continue
		}

		targetID, targetExists := symbolMap[ref.TargetSymbolName]
		if !targetExists {
			targetSymbols, err := i.store.FindSymbolByName(ref.TargetSymbolName)
			if err != nil || len(targetSymbols) == 0 {
				continue
			}
			targetID = targetSymbols[0].ID
		}

		err := i.store.InsertReference(store.Reference{
			SourceSymbolID: sourceID,
			TargetSymbolID: targetID,
			FilePath:       ref.FilePath,
			Line:           ref.Line,
			Kind:           ref.Kind,
		})
		if err != nil {
			fmt.Printf("Failed to insert reference: %v\n", err)
		}
	}

	return nil
}

func (i *Indexer) chunkFile(relPath, content string) []store.CodeChunk {
	lines := strings.Split(content, "\n")
	var chunks []store.CodeChunk
	chunkSize := 50
	overlap := 5

	for start := 0; start < len(lines); start += (chunkSize - overlap) {
		end := start + chunkSize
		if end > len(lines) {
			end = len(lines)
		}

		chunkText := strings.Join(lines[start:end], "\n")
		chunks = append(chunks, store.CodeChunk{
			FilePath:  relPath,
			StartLine: start + 1,
			EndLine:   end,
			Text:      chunkText,
		})

		if end == len(lines) {
			break
		}
	}
	return chunks
}

func getFileHash(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), size, nil
}

func shouldIgnoreDir(name string) bool {
	ignored := map[string]bool{
		".git": true, "node_modules": true, "dist": true, "build": true, "vendor": true, ".vscode": true, ".idea": true,
	}
	return ignored[name]
}

func shouldIndexFile(name string) bool {
	ext := filepath.Ext(name)
	// Add more extensions
	valid := map[string]bool{
		".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".py": true, ".md": true, ".json": true, ".yaml": true, ".yml": true,
	}
	return valid[ext]
}

func detectLanguage(path string) string {
	return strings.TrimPrefix(filepath.Ext(path), ".")
}
