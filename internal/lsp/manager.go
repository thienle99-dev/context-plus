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
	config   Config
	mu       sync.Mutex
}

func NewManager(rootPath string, cfg Config) *Manager {
	if cfg.Servers == nil {
		cfg = DefaultConfig()
	}
	return &Manager{
		clients:  make(map[string]*Client),
		rootPath: rootPath,
		config:   cfg,
	}
}

func (m *Manager) GetClient(lang string) (*Client, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if existing client is alive
	if client, ok := m.clients[lang]; ok {
		// We could check if process is still running here
		// For now assume alive
		return client, nil
	}

	// Lookup config
	srvCfg, ok := m.config.Servers[lang]
	if !ok {
		// Fallback for related languages (e.g. javascript -> typescript config) or error
		// Using the map in DefaultConfig, we duplicate configs for related langs.
		return nil, fmt.Errorf("unsupported language or no server configured: %s", lang)
	}

	cmd := srvCfg.Command
	args := srvCfg.Args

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
	// Apply env if any
	if len(srvCfg.Env) > 0 {
		client.cmd.Env = append(os.Environ(), srvCfg.Env...)
	}

	if err := client.Start(); err != nil {
		return nil, fmt.Errorf("failed to start %s: %w", cmd, err)
	}

	// Initialize with Root URI
	rootURI := "file://" + filepath.ToSlash(m.rootPath)
	if len(m.rootPath) > 0 && m.rootPath[0] != '/' {
		if runtime.GOOS == "windows" || filepath.Separator == '\\' {
			rootURI = "file:///" + filepath.ToSlash(m.rootPath)
		}
	}

	// Use timeout from config for init? Client.Initialize uses hardcoded currently.
	// We might pass context to Initialize later.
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
