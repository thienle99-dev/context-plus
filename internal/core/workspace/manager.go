package workspace

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/context-plus/server/internal/embeddings"
	"github.com/context-plus/server/internal/indexer"
	"github.com/context-plus/server/internal/lsp"
	"github.com/context-plus/server/internal/store"
	"github.com/context-plus/server/internal/watcher"
)

var logger = slog.New(slog.NewJSONHandler(os.Stderr, nil))

type Project struct {
	ID       string
	RootPath string
	Store    *store.Store
	Indexer  *indexer.Indexer
	Watcher  *watcher.Watcher
	LSP      *lsp.Manager
}

type Manager struct {
	projects map[string]*Project
	mu       sync.RWMutex
	baseDir  string // Where to store DBs
}

func NewManager(baseDir string) (*Manager, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, err
	}
	return &Manager{
		projects: make(map[string]*Project),
		baseDir:  baseDir,
	}, nil
}

func (m *Manager) GetProject(id string) (*Project, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.projects[id]
	if !ok {
		return nil, fmt.Errorf("project %s not found", id)
	}
	return p, nil
}

func (m *Manager) InitProject(rootPath, projectID string, useCentralDB bool) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Normalize root
	absRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}

	// Use directory name as project ID if not provided
	if projectID == "" {
		projectID = filepath.Base(absRoot)
	}

	if p, ok := m.projects[projectID]; ok {
		return p, nil
	}

	var dbPath string
	if useCentralDB {
		// Store DB in central directory
		dbPath = filepath.Join(m.baseDir, projectID+".db")
	} else {
		// Store DB in project root (Default)
		localDir := filepath.Join(absRoot, ".context-plus")
		if err := os.MkdirAll(localDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create local context dir: %w", err)
		}
		dbPath = filepath.Join(localDir, "index.db")
	}

	s, err := store.NewStore(dbPath)
	if err != nil {
		return nil, err
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	var embedder embeddings.Embedder
	if apiKey != "" {
		embedder = embeddings.NewOpenAIEmbedder(apiKey)
	} else {
		embedder = &embeddings.NoOpEmbedder{}
	}

	idx := indexer.NewIndexer(s, absRoot, embedder, indexer.DefaultConfig())

	w, err := watcher.NewWatcher(idx, absRoot)
	if err != nil {
		return nil, err
	}
	if err := w.Start(); err != nil {
		return nil, err
	}

	lspMgr := lsp.NewManager(absRoot, lsp.DefaultConfig())

	p := &Project{
		ID:       projectID,
		RootPath: absRoot,
		Store:    s,
		Indexer:  idx,
		Watcher:  w,
		LSP:      lspMgr,
	}
	m.projects[projectID] = p
	return p, nil
}

func (m *Manager) CloseProject(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	p, ok := m.projects[id]
	if !ok {
		return nil
	}

	if err := p.Watcher.Close(); err != nil {
		logger.Warn("Failed to close watcher for project", "project_id", id, "error", err)
	}
	p.LSP.Shutdown()
	if err := p.Store.Close(); err != nil {
		logger.Error("Failed to close store for project", "project_id", id, "error", err)
		return fmt.Errorf("failed to close store for project %s: %w", id, err)
	}

	delete(m.projects, id)
	return nil
}

func (m *Manager) ListProjects() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	projects := make([]string, 0, len(m.projects))
	for id := range m.projects {
		projects = append(projects, id)
	}
	return projects
}

// Close gracefully shuts down all projects
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var lastErr error
	for id, p := range m.projects {
		// Close indexer
		if p.Indexer != nil {
			p.Indexer.Close()
			logger.Debug("Closed indexer for project", "project_id", id)
		}

		// Close watcher
		if p.Watcher != nil {
			if err := p.Watcher.Close(); err != nil {
				logger.Warn("Failed to close watcher for project", "project_id", id, "error", err)
			} else {
				logger.Debug("Closed watcher for project", "project_id", id)
			}
		}

		// Shutdown LSP
		if p.LSP != nil {
			p.LSP.Shutdown()
			logger.Debug("Shutdown LSP for project", "project_id", id)
		}

		// Close store
		if p.Store != nil {
			if err := p.Store.Close(); err != nil {
				logger.Error("Failed to close store for project", "project_id", id, "error", err)
				lastErr = err
			} else {
				logger.Debug("Closed store for project", "project_id", id)
			}
		}
	}

	// Clear projects map
	m.projects = make(map[string]*Project)

	return lastErr
}
