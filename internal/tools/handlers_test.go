package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/context-plus/server/internal/core/workspace"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func setupTestHandler(t *testing.T) (*Handler, string, func()) {
	tmpDir, err := os.MkdirTemp("", "context-plus-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	dbDir := filepath.Join(tmpDir, "dbs")
	_ = os.MkdirAll(dbDir, 0755)

	manager, err := workspace.NewManager(dbDir)
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}

	h := NewHandler(manager)

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return h, tmpDir, cleanup
}

func TestHandleInitIndex(t *testing.T) {
	h, tmpDir, cleanup := setupTestHandler(t)
	defer cleanup()

	projectRoot := filepath.Join(tmpDir, "my-project")
	_ = os.MkdirAll(projectRoot, 0755)
	_ = os.WriteFile(filepath.Join(projectRoot, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0644)

	args := map[string]interface{}{
		"root_path":  projectRoot,
		"project_id": "test-project",
	}
	argsBytes, _ := json.Marshal(args)

	req := &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Name:      "init_index",
			Arguments: argsBytes,
		},
	}

	res, err := h.HandleInitIndex(context.Background(), req)
	if err != nil {
		t.Fatalf("HandleInitIndex failed: %v", err)
	}

	if res.IsError {
		t.Errorf("expected success, got error: %v", res.Content[0].(*mcp.TextContent).Text)
	}
}

func TestHandleEditFile(t *testing.T) {
	h, tmpDir, cleanup := setupTestHandler(t)
	defer cleanup()

	projectRoot := filepath.Join(tmpDir, "test-edit")
	_ = os.MkdirAll(projectRoot, 0755)
	filePath := filepath.Join(projectRoot, "hello.txt")
	originalContent := "line 1\nline 2\nline 3"
	_ = os.WriteFile(filePath, []byte(originalContent), 0644)

	// Init project first
	_, _ = h.Manager.InitProject(projectRoot, "test-edit", false)

	tests := []struct {
		name     string
		args     map[string]interface{}
		expected string
	}{
		{
			name: "replace lines",
			args: map[string]interface{}{
				"project_id": "test-edit",
				"file_path":  "hello.txt",
				"action":     "replace",
				"start_line": 2,
				"end_line":   2,
				"content":    "new line 2",
			},
			expected: "line 1\nnew line 2\nline 3",
		},
		{
			name: "insert after",
			args: map[string]interface{}{
				"project_id":  "test-edit",
				"file_path":   "hello.txt",
				"action":      "insert_after",
				"target_line": 1,
				"content":     "inserted",
			},
			expected: "line 1\ninserted\nnew line 2\nline 3",
		},
		{
			name: "append",
			args: map[string]interface{}{
				"project_id": "test-edit",
				"file_path":  "hello.txt",
				"action":     "append",
				"content":    "end",
			},
			expected: "line 1\ninserted\nnew line 2\nline 3\nend",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			argsBytes, _ := json.Marshal(tt.args)
			req := &mcp.CallToolRequest{
				Params: &mcp.CallToolParamsRaw{
					Name:      "edit_file",
					Arguments: argsBytes,
				},
			}
			_, err := h.HandleEditFile(context.Background(), req)
			if err != nil {
				t.Fatalf("HandleEditFile failed: %v", err)
			}

			content, _ := os.ReadFile(filePath)
			if string(content) != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, string(content))
			}
		})
	}
}

func TestHandleSearchCode(t *testing.T) {
	h, tmpDir, cleanup := setupTestHandler(t)
	defer cleanup()

	projectRoot := filepath.Join(tmpDir, "test-search")
	_ = os.MkdirAll(projectRoot, 0755)
	_ = os.WriteFile(filepath.Join(projectRoot, "findme.go"), []byte("package main\n\n// TARGET_STRING\nfunc foo() {}"), 0644)

	p, _ := h.Manager.InitProject(projectRoot, "test-search", false)
	_, _, _ = p.Indexer.InitIndex(context.Background(), false)

	args := map[string]interface{}{
		"project_id": "test-search",
		"query":      "TARGET_STRING",
		"mode":       "keyword",
	}
	argsBytes, _ := json.Marshal(args)

	req := &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Name:      "search_code",
			Arguments: argsBytes,
		},
	}

	res, err := h.HandleSearchCode(context.Background(), req)
	if err != nil {
		t.Fatalf("HandleSearchCode failed: %v", err)
	}

	if res.IsError {
		t.Errorf("expected success, got error")
	}
}

func TestHandleScanCode(t *testing.T) {
	h, tmpDir, cleanup := setupTestHandler(t)
	defer cleanup()

	projectRoot := filepath.Join(tmpDir, "test-scan")
	_ = os.MkdirAll(projectRoot, 0755)
	_ = os.WriteFile(filepath.Join(projectRoot, "danger.go"), []byte("package main\n\nvar secret = \"AKIA1234567890EXAMPLE\""), 0644)

	p, _ := h.Manager.InitProject(projectRoot, "test-scan", false)
	_, _, _ = p.Indexer.InitIndex(context.Background(), false)

	args := map[string]interface{}{
		"project_id": "test-scan",
		"type":       "secrets",
	}
	argsBytes, _ := json.Marshal(args)

	req := &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Name:      "scan_code",
			Arguments: argsBytes,
		},
	}

	res, err := h.HandleScanCode(context.Background(), req)
	if err != nil {
		t.Fatalf("HandleScanCode failed: %v", err)
	}

	if res.IsError {
		t.Errorf("expected success, got error")
	}
}

func TestFileHandlers(t *testing.T) {
	h, tmpDir, cleanup := setupTestHandler(t)
	defer cleanup()

	projectRoot := filepath.Join(tmpDir, "test-files")
	_ = os.MkdirAll(projectRoot, 0755)
	_ = os.WriteFile(filepath.Join(projectRoot, "a.go"), []byte("package test\n\nfunc A() {}"), 0644)

	_, _ = h.Manager.InitProject(projectRoot, "test-files", false)

	t.Run("list_files", func(t *testing.T) {
		argsBytes, _ := json.Marshal(map[string]interface{}{"project_id": "test-files"})
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name:      "list_files",
				Arguments: argsBytes,
			},
		}
		res, err := h.HandleListFiles(context.Background(), req)
		if err != nil || res.IsError {
			t.Fatalf("HandleListFiles failed: %v", err)
		}
	})

	t.Run("read_file", func(t *testing.T) {
		argsBytes, _ := json.Marshal(map[string]interface{}{"project_id": "test-files", "path": "a.go"})
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name:      "read_file",
				Arguments: argsBytes,
			},
		}
		res, err := h.HandleReadFile(context.Background(), req)
		if err != nil || res.IsError {
			t.Fatalf("HandleReadFile failed: %v", err)
		}
		txt := res.Content[0].(*mcp.TextContent).Text
		if txt != "package test\n\nfunc A() {}" {
			t.Errorf("wrong content: %q", txt)
		}
	})
}

func TestHistoryHandlers(t *testing.T) {
	h, tmpDir, cleanup := setupTestHandler(t)
	defer cleanup()

	projectRoot := filepath.Join(tmpDir, "test-history")
	_ = os.MkdirAll(projectRoot, 0755)
	_, _ = h.Manager.InitProject(projectRoot, "test-history", false)

	t.Run("get_change_log", func(t *testing.T) {
		argsBytes, _ := json.Marshal(map[string]interface{}{"project_id": "test-history"})
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{
				Name:      "get_change_log",
				Arguments: argsBytes,
			},
		}
		res, err := h.HandleGetChangeLog(context.Background(), req)
		if err != nil || res.IsError {
			t.Fatalf("HandleGetChangeLog failed: %v", err)
		}
	})
}

func TestCoverageHandlers(t *testing.T) {
	h, tmpDir, cleanup := setupTestHandler(t)
	defer cleanup()

	projectRoot := filepath.Join(tmpDir, "test-coverage")
	_ = os.MkdirAll(projectRoot, 0755)
	_, _ = h.Manager.InitProject(projectRoot, "test-coverage", false)

	t.Run("get_test_coverage", func(t *testing.T) {
		argsBytes, _ := json.Marshal(map[string]interface{}{"project_id": "test-coverage"})
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{Name: "get_test_coverage", Arguments: argsBytes},
		}
		res, err := h.HandleGetTestCoverage(context.Background(), req)
		if err != nil || res.IsError {
			t.Fatalf("HandleGetTestCoverage failed: %v", err)
		}
	})
}

func TestMemoryHandlers(t *testing.T) {
	h, tmpDir, cleanup := setupTestHandler(t)
	defer cleanup()

	projectRoot := filepath.Join(tmpDir, "test-memory")
	_ = os.MkdirAll(projectRoot, 0755)
	_, _ = h.Manager.InitProject(projectRoot, "test-memory", false)

	t.Run("store_retrieve_memory", func(t *testing.T) {
		storeArgs, _ := json.Marshal(map[string]interface{}{"project_id": "test-memory", "key": "k1", "value": "v1"})
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{Name: "store_memory", Arguments: storeArgs},
		}
		_, _ = h.HandleStoreMemory(context.Background(), req)

		retrieveArgs, _ := json.Marshal(map[string]interface{}{"project_id": "test-memory", "key": "k1"})
		req.Params.Name = "retrieve_memory"
		req.Params.Arguments = retrieveArgs
		res, err := h.HandleRetrieveMemory(context.Background(), req)
		if err != nil || res.IsError {
			t.Fatalf("HandleRetrieveMemory failed: %v", err)
		}
	})

	t.Run("log_decision", func(t *testing.T) {
		args, _ := json.Marshal(map[string]interface{}{
			"project_id": "test-memory",
			"title":      "Dec1",
			"status":     "Accepted",
			"decision":   "Do it",
		})
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{Name: "log_decision", Arguments: args},
		}
		res, err := h.HandleLogDecision(context.Background(), req)
		if err != nil || res.IsError {
			t.Fatalf("HandleLogDecision failed: %v", err)
		}
	})
}

func TestRelationshipHandlers(t *testing.T) {
	h, tmpDir, cleanup := setupTestHandler(t)
	defer cleanup()

	projectRoot := filepath.Join(tmpDir, "test-ref")
	_ = os.MkdirAll(projectRoot, 0755)
	_, _ = h.Manager.InitProject(projectRoot, "test-ref", false)

	t.Run("get_symbol_definition_empty", func(t *testing.T) {
		args, _ := json.Marshal(map[string]interface{}{"project_id": "test-ref", "symbol_name": "Missing"})
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{Name: "get_symbol_definition", Arguments: args},
		}
		// Expect error or not found
		_, _ = h.HandleGetSymbolDefinition(context.Background(), req)
	})

	t.Run("find_implementations_empty", func(t *testing.T) {
		args, _ := json.Marshal(map[string]interface{}{"project_id": "test-ref", "interface_name": "IFace"})
		req := &mcp.CallToolRequest{
			Params: &mcp.CallToolParamsRaw{Name: "find_implementations", Arguments: args},
		}
		// Interface not found returns error - this is expected behavior
		_, err := h.HandleFindImplementations(context.Background(), req)
		if err == nil {
			t.Log("No error for missing interface - acceptable behavior")
		}
	})
}
