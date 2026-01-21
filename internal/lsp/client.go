package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Client struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	logger *slog.Logger

	seq     int
	pending map[int]chan Response
	mu      sync.Mutex

	// Store diagnostics for retrieval
	Diagnostics map[string][]Diagnostic
	diagMu      sync.RWMutex

	running bool
}

func NewClient(command string, args []string) *Client {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	return &Client{
		cmd:         exec.Command(command, args...),
		logger:      logger,
		pending:     make(map[int]chan Response),
		Diagnostics: make(map[string][]Diagnostic),
	}
}

func NewClientWithStreams(in io.WriteCloser, out io.ReadCloser) *Client {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	return &Client{
		stdin:       in,
		stdout:      out,
		logger:      logger,
		pending:     make(map[int]chan Response),
		Diagnostics: make(map[string][]Diagnostic),
	}
}

func (c *Client) Start() error {
	if c.cmd != nil {
		var err error
		c.stdin, err = c.cmd.StdinPipe()
		if err != nil {
			return err
		}
		c.stdout, err = c.cmd.StdoutPipe()
		if err != nil {
			return err
		}

		if err := c.cmd.Start(); err != nil {
			return err
		}
	} else if c.stdin == nil || c.stdout == nil {
		return fmt.Errorf("client not initialized with command or streams")
	}

	c.mu.Lock()
	c.running = true
	c.mu.Unlock()

	go c.listen()
	return nil
}

func (c *Client) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

func (c *Client) Stop() error {
	c.mu.Lock()
	c.running = false
	c.mu.Unlock()

	if c.cmd != nil && c.cmd.Process != nil {
		return c.cmd.Process.Kill()
	}
	return nil
}

func (c *Client) Call(method string, params interface{}) (json.RawMessage, error) {
	return c.CallContext(context.Background(), method, params)
}

func (c *Client) CallContext(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	c.mu.Lock()
	c.seq++
	id := c.seq
	ch := make(chan Response, 1)
	c.pending[id] = ch
	c.mu.Unlock()

	req := Request{
		JSONRPC: JSONRPCVersion,
		ID:      id,
		Method:  method,
		Params:  params,
	}

	if err := c.send(req); err != nil {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
		return nil, err
	}

	select {
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
		return nil, ctx.Err()
	case resp := <-ch:
		if resp.Error != nil {
			return nil, fmt.Errorf("LSP error %d: %s", resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil
	}
}

func (c *Client) Notify(method string, params interface{}) error {
	notif := Notification{
		JSONRPC: JSONRPCVersion,
		Method:  method,
		Params:  params,
	}
	return c.send(notif)
}

func (c *Client) send(msg interface{}) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// Header
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, err := c.stdin.Write([]byte(header)); err != nil {
		return err
	}
	if _, err := c.stdin.Write(body); err != nil {
		return err
	}
	return nil
}

func (c *Client) listen() {
	reader := bufio.NewReader(c.stdout)

	for {
		// Read Header
		var contentLength int
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				c.logger.Error("LSP Read Error", "error", err)
				return
			}
			line = strings.TrimSpace(line)
			if line == "" {
				break // End of headers
			}
			if strings.HasPrefix(line, "Content-Length:") {
				val := strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:"))
				contentLength, _ = strconv.Atoi(val)
			}
		}

		// Read Body
		body := make([]byte, contentLength)
		_, err := io.ReadFull(reader, body)
		if err != nil {
			c.logger.Error("LSP Body Read Error", "error", err)
			return
		}

		// Handle Message
		c.handleMessage(body)
	}
}

func (c *Client) handleMessage(body []byte) {
	// Try parsing as Response first
	var resp Response
	// We parse into map to check fields generally first?
	// Or just decode raw first.

	// Quick check for ID
	if err := json.Unmarshal(body, &resp); err == nil && resp.ID != nil {
		// It's a response
		idFloat, ok := resp.ID.(float64) // JSON numbers are floats usually
		if !ok {
			return
		}
		id := int(idFloat)

		c.mu.Lock()
		ch, ok := c.pending[id]
		if ok {
			delete(c.pending, id)
			ch <- resp
		}
		c.mu.Unlock()
		return
	}

	// Check Request/Notification from server
	// e.g. textDocument/publishDiagnostics
	var msg struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	if err := json.Unmarshal(body, &msg); err == nil && msg.Method != "" {
		if msg.Method == "textDocument/publishDiagnostics" {
			var params PublishDiagnosticsParams
			if err := json.Unmarshal(msg.Params, &params); err == nil {
				c.diagMu.Lock()
				c.Diagnostics[params.URI] = params.Diagnostics
				c.diagMu.Unlock()
			}
		}
	}
}

func (c *Client) Initialize(rootURI string) error {
	params := InitializeParams{
		ProcessID: os.Getpid(),
		RootURI:   rootURI,
		Capabilities: ClientCapabilities{
			TextDocument: TextDocumentClientCapabilities{
				Completion: CompletionClientCapabilities{
					CompletionItem: struct {
						SnippetSupport bool `json:"snippetSupport,omitempty"`
					}{SnippetSupport: true},
				},
			},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, err := c.CallContext(ctx, "initialize", params)
	if err != nil {
		return err
	}

	// Send "initialized" notification
	return c.Notify("initialized", struct{}{})
}

func (c *Client) GetDiagnostics(uri string) []Diagnostic {
	c.diagMu.RLock()
	defer c.diagMu.RUnlock()
	if d, ok := c.Diagnostics[uri]; ok {
		res := make([]Diagnostic, len(d))
		copy(res, d)
		return res
	}
	return nil
}

func (c *Client) Hover(ctx context.Context, uri string, line, char int) (*Hover, error) {
	params := TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: line, Character: char},
	}
	res, err := c.CallContext(ctx, "textDocument/hover", params)
	if err != nil {
		return nil, err
	}

	if string(res) == "null" {
		return nil, nil
	}

	var h Hover
	if err := json.Unmarshal(res, &h); err != nil {
		return nil, err
	}
	return &h, nil
}

func (c *Client) Definition(ctx context.Context, uri string, line, char int) ([]Location, error) {
	params := TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: line, Character: char},
	}
	res, err := c.CallContext(ctx, "textDocument/definition", params)
	if err != nil {
		return nil, err
	}

	if string(res) == "null" {
		return nil, nil
	}

	var locs []Location
	// Try array first
	if err := json.Unmarshal(res, &locs); err == nil {
		return locs, nil
	}
	// Try single
	var loc Location
	if err := json.Unmarshal(res, &loc); err == nil {
		return []Location{loc}, nil
	}
	return nil, fmt.Errorf("invalid definition result")
}

func (c *Client) Completion(ctx context.Context, uri string, line, char int) (*CompletionList, error) {
	params := CompletionParams{
		TextDocumentPositionParams: TextDocumentPositionParams{
			TextDocument: TextDocumentIdentifier{URI: uri},
			Position:     Position{Line: line, Character: char},
		},
	}
	res, err := c.CallContext(ctx, "textDocument/completion", params)
	if err != nil {
		return nil, err
	}

	// Result: CompletionList or []CompletionItem
	var list CompletionList
	if err := json.Unmarshal(res, &list); err == nil {
		return &list, nil
	}

	var items []CompletionItem
	if err := json.Unmarshal(res, &items); err == nil {
		return &CompletionList{Items: items}, nil
	}

	return nil, fmt.Errorf("invalid completion result")
}

func (c *Client) Rename(ctx context.Context, uri string, line, char int, newName string) (*WorkspaceEdit, error) {
	params := RenameParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     Position{Line: line, Character: char},
		NewName:      newName,
	}
	res, err := c.CallContext(ctx, "textDocument/rename", params)
	if err != nil {
		return nil, err
	}

	if string(res) == "null" {
		return nil, nil
	}

	var edit WorkspaceEdit
	if err := json.Unmarshal(res, &edit); err != nil {
		return nil, err
	}
	return &edit, nil
}
