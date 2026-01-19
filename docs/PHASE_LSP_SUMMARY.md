# LSP Integration Start Summary

## Achievements

### 1. LSP Client Core (`internal/lsp`)

- **Architecture**: Created a robust `Client` struct that wraps a language server process (e.g., `gopls`).
- **Communication**: Implemented full JSON-RPC 2.0 over Stdin/Stdout with header framing (`Content-Length`).
- **Protocol Support**:
  - `Initialize`: Handshake with capabilities.
  - `Call`: Synchronous request/response.
  - `Notify`: Asynchronous notifications.
  - `PublishDiagnostics`: Captures and stores diagnostic messages from the server.

### 2. Roadmap Updated

- Added detailed tasks for LSP features (`diagnostics`, `hover`, `completions`).
- Added "Advanced Refactoring" and "Long-term Memory" sections.

## Next Steps

1.  **LSP Manager**: Create a registry to manage LSP clients per project and language.
2.  **Synchronization**: Hook into `Watcher` or `WriteFile` events to send `textDocument/didOpen` and `didChange` to the LSP.
3.  **Tools**: Expose LSP capabilities via MCP tools.
