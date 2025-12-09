package lsp

import (
	"fmt"
	"os/exec"
	"sync"
)

type Manager struct {
	clients  map[string]*Client // key: language ("go", "typescript")
	rootPath string
	mu       sync.Mutex
}

func NewManager(rootPath string) *Manager {
	return &Manager{
		clients:  make(map[string]*Client),
		rootPath: rootPath,
	}
}

func (m *Manager) GetClient(lang string) (*Client, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if client, ok := m.clients[lang]; ok {
		return client, nil
	}

	// Start new client
	var cmd string
	var args []string

	switch lang {
	case "go":
		cmd = "gopls"
		args = []string{"serve"}
	case "typescript", "javascript", "typescriptreact", "javascriptreact":
		cmd = "typescript-language-server"
		args = []string{"--stdio"}
	case "python":
		cmd = "pylsp" // python-lsp-server
		args = []string{}
	default:
		return nil, fmt.Errorf("unsupported language or no server configured: %s", lang)
	}

	path, err := exec.LookPath(cmd)
	if err != nil {
		return nil, fmt.Errorf("%s not found in PATH: %w", cmd, err)
	}

	client := NewClient(path, args)
	if err := client.Start(); err != nil {
		return nil, fmt.Errorf("failed to start %s: %w", cmd, err)
	}

	// Initialize with Root URI (file://...)
	// Assuming rootPath is absolute path.
	rootURI := "file://" + m.rootPath
	// On Windows, handling URIs correctly is tricky (file:///C:/Users...),
	// but rudimentary "file://" + path often works for local servers or requires util.
	// For simplicity:
	if len(m.rootPath) > 0 && m.rootPath[0] != '/' {
		rootURI = "file:///" + m.rootPath // Windows simplistic
	}

	if err := client.Initialize(rootURI); err != nil {
		client.Stop()
		return nil, fmt.Errorf("failed to initialize %s: %w", cmd, err)
	}

	m.clients[lang] = client
	return client, nil
}

func (m *Manager) Shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.clients {
		c.Stop()
	}
	m.clients = make(map[string]*Client)
}
