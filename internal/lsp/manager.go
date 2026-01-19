package lsp

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	if err != nil && lang == "go" {
		// Try to find gopls in GOPATH/bin or HOME/go/bin
		commonPaths := []string{}
		if gopath := os.Getenv("GOPATH"); gopath != "" {
			commonPaths = append(commonPaths, filepath.Join(gopath, "bin", "gopls.exe"), filepath.Join(gopath, "bin", "gopls"))
		}
		if home, err := os.UserHomeDir(); err == nil {
			commonPaths = append(commonPaths, filepath.Join(home, "go", "bin", "gopls.exe"), filepath.Join(home, "go", "bin", "gopls"))
		}

		found := false
		for _, p := range commonPaths {
			if _, err := os.Stat(p); err == nil {
				path = p
				found = true
				break
			}
		}

		if !found {
			return nil, fmt.Errorf("%s not found in PATH or standard locations: %w", cmd, err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("%s not found in PATH: %w", cmd, err)
	}

	client := NewClient(path, args)
	if err := client.Start(); err != nil {
		return nil, fmt.Errorf("failed to start %s: %w", cmd, err)
	}

	// Initialize with Root URI (file://...)
	// On Windows, gopls expects file:///C:/Path/To/Project (all forward slashes)
	rootURI := "file://" + filepath.ToSlash(m.rootPath)
	if len(m.rootPath) > 0 && m.rootPath[0] != '/' {
		// If it doesn't start with / (Unix), it's likely Windows (C:\...), so prepend /
		if runtime.GOOS == "windows" || filepath.Separator == '\\' {
			rootURI = "file:///" + filepath.ToSlash(m.rootPath)
		}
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
