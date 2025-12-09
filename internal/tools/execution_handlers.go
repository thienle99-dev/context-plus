package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) runTestsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "run_tests",
		Description: "Run project tests (go test, npm test, etc.)",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"path":       map[string]interface{}{"type": "string", "description": "Specific path/package to test"},
				"verbose":    map[string]interface{}{"type": "boolean"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleRunTests(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Path      string `json:"path"`
		Verbose   bool   `json:"verbose"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	// Detect test command
	var cmd *exec.Cmd
	cwd := p.RootPath

	if _, err := os.Stat(filepath.Join(p.RootPath, "go.mod")); err == nil {
		// Go project
		testArgs := []string{"test"}
		if args.Verbose {
			testArgs = append(testArgs, "-v")
		}
		if args.Path != "" {
			// Normalize path to package
			// If path is relative file, convert to package
			testArgs = append(testArgs, args.Path)
		} else {
			testArgs = append(testArgs, "./...")
		}
		cmd = exec.Command("go", testArgs...)
	} else if _, err := os.Stat(filepath.Join(p.RootPath, "package.json")); err == nil {
		// Node project
		// Use npm or yarn or pnpm
		manager := "npm"
		if _, err := os.Stat(filepath.Join(p.RootPath, "pnpm-lock.yaml")); err == nil {
			manager = "pnpm"
		} else if _, err := os.Stat(filepath.Join(p.RootPath, "yarn.lock")); err == nil {
			manager = "yarn"
		}

		cmdArgs := []string{"test"}
		if args.Path != "" {
			cmdArgs = append(cmdArgs, args.Path) // passed to script
		}
		cmd = exec.Command(manager, cmdArgs...)
	} else {
		return nil, fmt.Errorf("could not detect test runner (no go.mod or package.json)")
	}

	cmd.Dir = cwd
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	output := stdout.String() + stderr.String()

	// Truncate output if too long (e.g. 50KB)
	if len(output) > 50000 {
		output = output[:50000] + "\n... (output truncated)"
	}

	status := "success"
	if err != nil {
		status = "failure"
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Tests finished with status: %s\n\nOutput:\n%s", status, output),
			},
		},
		IsError: err != nil,
	}, nil
}

func (h *Handler) runLinterTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "run_linter",
		Description: "Run project linter (golangci-lint, eslint)",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleRunLinter(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	cwd := p.RootPath

	if _, err := os.Stat(filepath.Join(p.RootPath, "go.mod")); err == nil {
		// Try golangci-lint, fall back to go vet
		if _, err := exec.LookPath("golangci-lint"); err == nil {
			cmd = exec.Command("golangci-lint", "run")
		} else {
			cmd = exec.Command("go", "vet", "./...")
		}
	} else if _, err := os.Stat(filepath.Join(p.RootPath, "package.json")); err == nil {
		// Run npm run lint if exists
		cmd = exec.Command("npm", "run", "lint")
	} else {
		return nil, fmt.Errorf("could not detect linter")
	}

	cmd.Dir = cwd
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	output := stdout.String() + stderr.String()

	if len(output) > 50000 {
		output = output[:50000] + "\n... (output truncated)"
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Linter output:\n%s", output),
			},
		},
		IsError: err != nil,
	}, nil
}

func (h *Handler) installDependenciesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "install_dependencies",
		Description: "Install project dependencies (go mod tidy, npm install)",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleInstallDependencies(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	cwd := p.RootPath

	if _, err := os.Stat(filepath.Join(p.RootPath, "go.mod")); err == nil {
		cmd = exec.Command("go", "mod", "tidy")
	} else if _, err := os.Stat(filepath.Join(p.RootPath, "package.json")); err == nil {
		manager := "npm"
		if _, err := os.Stat(filepath.Join(p.RootPath, "pnpm-lock.yaml")); err == nil {
			manager = "pnpm"
		} else if _, err := os.Stat(filepath.Join(p.RootPath, "yarn.lock")); err == nil {
			manager = "yarn"
		}
		cmd = exec.Command(manager, "install")
	} else {
		return nil, fmt.Errorf("could not detect dependency manager")
	}

	cmd.Dir = cwd
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	output := stdout.String() + stderr.String()

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Install output:\n%s", output),
			},
		},
		IsError: err != nil,
	}, nil
}
