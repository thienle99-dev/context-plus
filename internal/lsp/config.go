package lsp

import "time"

type ServerConfig struct {
	Command string
	Args    []string
	Env     []string // Optional environment variables
}

type Config struct {
	Servers map[string]ServerConfig // key: language e.g. "go", "typescript"
	Timeout time.Duration
}

func DefaultConfig() Config {
	return Config{
		Servers: map[string]ServerConfig{
			"go": {
				Command: "gopls",
				Args:    []string{"serve"},
			},
			"typescript": {
				Command: "typescript-language-server",
				Args:    []string{"--stdio"},
			},
			"javascript": {
				Command: "typescript-language-server",
				Args:    []string{"--stdio"},
			},
			"typescriptreact": {
				Command: "typescript-language-server",
				Args:    []string{"--stdio"},
			},
			"javascriptreact": {
				Command: "typescript-language-server",
				Args:    []string{"--stdio"},
			},
			"python": {
				Command: "pylsp",
				Args:    []string{},
			},
		},
		Timeout: 30 * time.Second,
	}
}
