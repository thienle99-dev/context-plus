package workspace

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/context-plus/server/internal/indexer"
	"github.com/context-plus/server/internal/store"
	"github.com/context-plus/server/internal/watcher"
)

type Project struct {
	ID       string
	RootPath string
	Store    *store.Store
	Indexer  *indexer.Indexer
	Watcher  *watcher.Watcher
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

func (m *Manager) InitProject(rootPath, projectID string) (*Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Normalize root
	absRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}

	if projectID == "" {
		hash := sha256.Sum256([]byte(absRoot))
		projectID = hex.EncodeToString(hash[:])[:8]
	}

	if p, ok := m.projects[projectID]; ok {
		return p, nil
	}

	dbPath := filepath.Join(m.baseDir, projectID+".db")
	s, err := store.NewStore(dbPath)
	if err != nil {
		return nil, err
	}

	idx := indexer.NewIndexer(s, absRoot)

	w, err := watcher.NewWatcher(idx, absRoot)
	if err != nil {
		return nil, err
	}
	if err := w.Start(); err != nil {
		return nil, err
	}

	p := &Project{
		ID:       projectID,
		RootPath: absRoot,
		Store:    s,
		Indexer:  idx,
		Watcher:  w,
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
		// Log error but continue
	}
	if err := p.Store.Close(); err != nil {
		return err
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
