package indexer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/context-plus/server/internal/embeddings"
	"github.com/context-plus/server/internal/fs"
	"github.com/context-plus/server/internal/parser"
	"github.com/context-plus/server/internal/store"
)

// Indexer manages the indexing of a workspace for code navigation and analysis.
type Indexer struct {
	store    *store.Store
	rootPath string
	embedder embeddings.Embedder
	logger   *slog.Logger

	jobs chan string
	quit chan struct{}
	wg   sync.WaitGroup

	ctx    context.Context
	cancel context.CancelFunc

	config  Config
	metrics Metrics
	mu      sync.RWMutex // Protects metrics

	// Batch processing
	batchMu      sync.Mutex
	pendingFiles []pendingFile
	batchTimer   *time.Timer
}

type pendingFile struct {
	absPath string
	content []byte
	hash    string
	size    int64
}

// NewIndexer creates a new Indexer instance.
func NewIndexer(s *store.Store, root string, embedder embeddings.Embedder, cfg Config) *Indexer {
	if cfg.WorkerCount == 0 {
		cfg = DefaultConfig()
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, cancel := context.WithCancel(context.Background())
	ix := &Indexer{
		store:    s,
		rootPath: root,
		embedder: embedder,
		logger:   logger,
		jobs:     make(chan string, cfg.QueueSize),
		quit:     make(chan struct{}),
		ctx:      ctx,
		cancel:   cancel,
		config:   cfg,
	}
	ix.StartWorkers(cfg.WorkerCount)
	return ix
}

func (i *Indexer) StartWorkers(count int) {
	for n := 0; n < count; n++ {
		i.wg.Add(1)
		go i.worker()
	}
}

func (i *Indexer) updateMetrics(fn func(*Metrics)) {
	i.mu.Lock()
	defer i.mu.Unlock()
	fn(&i.metrics)
}

func (i *Indexer) GetMetrics() Metrics {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.metrics
}

func (i *Indexer) worker() {
	defer i.wg.Done()
	for {
		select {
		case path := <-i.jobs:
			start := time.Now()

			// Update queue depth metric
			i.updateMetrics(func(m *Metrics) {
				m.QueueDepth = len(i.jobs)
			})

			if err := i.indexFile(i.ctx, path); err != nil {
				if err != context.Canceled {
					i.logger.Error("Failed to index file", "path", path, "error", err, "duration_ms", time.Since(start).Milliseconds())
					i.updateMetrics(func(m *Metrics) { m.Errors++ })
				}
			} else {
				i.updateMetrics(func(m *Metrics) {
					m.TotalIndexed++
					m.LastIndexed = time.Now()
					// Track processing rate (simple averaging)
					m.ProcessingRate = float64(m.TotalIndexed) / time.Since(start).Seconds()
				})
			}

		case <-i.quit:
			return
		case <-i.ctx.Done():
			return
		}
	}
}

func (i *Indexer) Close() {
	i.cancel()
	close(i.quit)
	i.wg.Wait()
}

// InitIndex walks and enqueues all files. Returns number of files ENQUEUED
func (i *Indexer) InitIndex(ctx context.Context, force bool) (int, int64, error) {
	start := time.Now()

	// Collect files first (fast), then enqueue in batches
	var files []string
	var mu sync.Mutex

	err := filepath.WalkDir(i.rootPath, func(path string, d os.DirEntry, err error) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err != nil {
			i.logger.Error("Walk error", "path", path, "error", err)
			return nil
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

		mu.Lock()
		files = append(files, path)
		mu.Unlock()
		return nil
	})

	if err != nil {
		return 0, time.Since(start).Milliseconds(), err
	}

	// Enqueue files with non-blocking sends where possible
	count := 0
	for _, path := range files {
		select {
		case <-ctx.Done():
			return count, time.Since(start).Milliseconds(), ctx.Err()
		case i.jobs <- path:
			count++
		}
	}

	return count, time.Since(start).Milliseconds(), nil
}

// RefreshIndex checks for changes.
func (i *Indexer) RefreshIndex(ctx context.Context) (int, int, int, error) {
	knownFiles, err := i.store.ListFiles(ctx)
	if err != nil {
		return 0, 0, 0, err
	}
	knownMap := make(map[string]bool)
	for _, f := range knownFiles {
		knownMap[f.Path] = true
	}

	visited := make(map[string]bool)
	added := 0

	err = filepath.WalkDir(i.rootPath, func(path string, d os.DirEntry, err error) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err != nil {
			return nil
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
			i.jobs <- path
		} else {
			// Enqueue for hash check in worker to be safe and simple
			i.jobs <- path
		}
		return nil
	})

	deleted := 0
	for path := range knownMap {
		if !visited[path] {
			if err := i.store.DeleteFile(ctx, path); err != nil {
				i.logger.Error("Failed to delete file", "path", path, "error", err)
			}
			deleted++
		}
	}

	return added, 0, deleted, err
}

func (i *Indexer) UpdateFile(ctx context.Context, absPath string) error {
	select {
	case i.jobs <- absPath:
	default:
		i.logger.Warn("Indexer queue full, dropping update", "path", absPath)
	}
	return nil
}

func (i *Indexer) RemoveFile(ctx context.Context, absPath string) error {
	relPath, err := fs.RelPath(i.rootPath, absPath)
	if err != nil {
		return err
	}
	return i.store.DeleteFile(ctx, relPath)
}

func (i *Indexer) indexFile(ctx context.Context, absPath string) error {
	hash, size, err := getFileHash(absPath)
	if err != nil {
		return fmt.Errorf("failed to hash file %s: %w", absPath, err)
	}

	relPath, err := fs.RelPath(i.rootPath, absPath)
	if err != nil {
		return fmt.Errorf("failed to get relative path for %s: %w", absPath, err)
	}

	existing, found, err := i.store.GetFile(ctx, relPath)
	if err != nil {
		return fmt.Errorf("failed to check existing file %s: %w", relPath, err)
	}
	if found && existing.Hash == hash {
		return nil // File unchanged, skip indexing
	}

	content, err := os.ReadFile(absPath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", absPath, err)
	}

	chunks := i.chunkFile(relPath, string(content))

	// Embeddings
	var texts []string
	for _, c := range chunks {
		texts = append(texts, c.Text)
	}

	// Only embed if we have a real embedder.
	// We can check type or just rely on error?
	// EmbedBatch returns error if not configured.
	vectors, err := i.embedder.EmbedBatch(texts)
	if err == nil && len(vectors) == len(chunks) {
		for idx, v := range vectors {
			chunks[idx].Vector = v
		}
	} else if err != nil {
		// Log debug/warn but don't fail indexing
		// i.logger.Debug("Embedding skipped/failed", "path", relPath, "error", err)
	}

	meta := store.FileMeta{
		Path:     relPath,
		Hash:     hash,
		Size:     size,
		ModTime:  time.Now().Unix(),
		Language: detectLanguage(relPath),
		LOC:      len(strings.Split(string(content), "\n")),
	}

	if err := i.store.UpsertFile(ctx, meta); err != nil {
		return fmt.Errorf("failed to upsert file metadata for %s: %w", relPath, err)
	}

	// ReplaceChunks also stores vectors now
	if err := i.store.ReplaceChunks(ctx, relPath, chunks); err != nil {
		return fmt.Errorf("failed to replace chunks for %s: %w", relPath, err)
	}

	if err := i.indexSymbols(ctx, relPath, content); err != nil {
		i.logger.Warn("Symbol indexing failed", "path", relPath, "error", err)
	}

	return nil
}

func (i *Indexer) indexSymbols(ctx context.Context, relPath string, content []byte) error {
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

	if err := i.store.DeleteSymbols(ctx, relPath); err != nil {
		return err
	}

	// Use batch insert for symbols - much faster than individual inserts
	if len(res.Symbols) > 0 {
		symbolMap, err := i.store.BatchInsertSymbols(ctx, res.Symbols)
		if err != nil {
			// Fallback to individual inserts
			symbolMap = make(map[string]int64)
			for _, sym := range res.Symbols {
				id, err := i.store.InsertSymbol(ctx, sym)
				if err != nil {
					return err
				}
				symbolMap[sym.Name] = id
			}
		}

		// Prepare references for batch insert
		if len(res.References) > 0 {
			refs := make([]store.Reference, 0, len(res.References))
			for _, ref := range res.References {
				sourceID, sourceExists := symbolMap[ref.SourceSymbolName]
				if !sourceExists {
					continue
				}

				targetID, targetExists := symbolMap[ref.TargetSymbolName]
				if !targetExists {
					targetSymbols, err := i.store.FindSymbolByName(ctx, ref.TargetSymbolName)
					if err != nil || len(targetSymbols) == 0 {
						continue
					}
					targetID = targetSymbols[0].ID
				}

				refs = append(refs, store.Reference{
					SourceSymbolID: sourceID,
					TargetSymbolID: targetID,
					FilePath:       ref.FilePath,
					Line:           ref.Line,
					Kind:           ref.Kind,
				})
			}

			// Batch insert all references
			if err := i.store.BatchInsertReferences(ctx, refs); err != nil {
				i.logger.Warn("Batch reference insert failed", "path", relPath, "error", err)
			}
		}
	}

	return nil
}

func (i *Indexer) chunkFile(relPath, content string) []store.CodeChunk {
	lines := strings.Split(content, "\n")
	var chunks []store.CodeChunk
	chunkSize := i.config.ChunkSize
	overlap := i.config.ChunkOverlap

	// Use defaults if not configured
	if chunkSize <= 0 {
		chunkSize = DefaultChunkSize
	}
	if overlap <= 0 {
		overlap = DefaultChunkOverlap
	}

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
	valid := map[string]bool{
		".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".py": true, ".md": true, ".json": true, ".yaml": true, ".yml": true,
	}
	return valid[ext]
}

func detectLanguage(path string) string {
	return strings.TrimPrefix(filepath.Ext(path), ".")
}

func (i *Indexer) Embed(text string) ([]float32, error) {
	return i.embedder.Embed(text)
}
