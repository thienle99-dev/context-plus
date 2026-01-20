package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"
)

// MockServer acts as an LSP server over pipes
type MockServer struct {
	in  io.Reader
	out io.Writer
}

func (s *MockServer) Run(ctx context.Context) {
	reader := bufio.NewReader(s.in)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			// Read Header
			var contentLength int
			for {
				line, err := reader.ReadString('\n')
				if err != nil {
					return
				}
				line = strings.TrimSpace(line)
				if line == "" {
					break
				}
				if strings.HasPrefix(line, "Content-Length:") {
					val := strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:"))
					contentLength, _ = strconv.Atoi(val)
				}
			}

			if contentLength == 0 {
				continue
			}

			// Read Body
			body := make([]byte, contentLength)
			_, err := io.ReadFull(reader, body)
			if err != nil {
				return
			}

			s.handleMessage(body)
		}
	}
}

func (s *MockServer) handleMessage(body []byte) {
	var req Request
	if err := json.Unmarshal(body, &req); err == nil && req.Method != "" {
		// It's a request
		if req.Method == "initialize" {
			// Reply
			resp := Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  json.RawMessage(`{"capabilities":{}}`),
			}
			s.send(resp)
		} else if req.Method == "textDocument/hover" {
			resp := Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  json.RawMessage(`{"contents": "Mock Hover"}`),
			}
			s.send(resp)
		}
	} else {
		// Notification or error
	}
}

func (s *MockServer) send(msg interface{}) {
	body, _ := json.Marshal(msg)
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
	s.out.Write([]byte(header))
	s.out.Write(body)
}

func TestClient_Integration(t *testing.T) {
	// P1: Client writes to S_in, Server reads from S_in
	// P2: Server writes to C_in, Client reads from C_in
	sInReader, cOutWriter := io.Pipe()
	cInReader, sOutWriter := io.Pipe()

	server := &MockServer{
		in:  sInReader,
		out: sOutWriter,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go server.Run(ctx)

	client := NewClientWithStreams(cOutWriter, cInReader)
	// Start client listener
	client.Start()

	// Test Initialize
	initParams := InitializeParams{RootURI: "file:///tmp"}
	// We need to use CallContext because Call assumes background, but here we want to control timeout
	// if something goes wrong in test.

	// Wait a bit for goroutines
	time.Sleep(10 * time.Millisecond)

	res, err := client.CallContext(ctx, "initialize", initParams)
	if err != nil {
		t.Fatalf("Initialize call failed: %v", err)
	}
	t.Logf("Initialize result: %s", string(res))

	// Test Hover
	hoverParams := TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: "file:///tmp/main.go"},
		Position:     Position{Line: 1, Character: 1},
	}
	res, err = client.CallContext(ctx, "textDocument/hover", hoverParams)
	if err != nil {
		t.Fatalf("Hover call failed: %v", err)
	}

	var h Hover
	if err := json.Unmarshal(res, &h); err != nil {
		t.Errorf("Failed to unmarshal hover: %v", err)
	}

	if h.Contents == nil {
		t.Error("Expected hover contents, got nil")
	}

	// Clean up
	cOutWriter.Close()
	sOutWriter.Close()
}
