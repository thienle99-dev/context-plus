# Go MCP Server: Project Indexer & File Manager (V4)

You are an expert backend engineer and Go developer, specializing in building MCP (Model Context Protocol) servers and code-indexing tools.

I want you to DESIGN and IMPLEMENT a complete MCP server in Go that works as a **project indexer + file manager + searcher + advanced code intelligence tool**.

## HIGH-LEVEL GOAL

Build a Go MCP server (using official `go-sdk`) that upgrades a standard indexer into a comprehensive **Project Intelligence Engine**.

### Key Capabilities

1.  **Deep Indexing**: Text, Symbols, and Call/Import Graphs.
2.  **Structural Understanding**: Architecture mapping and automatic layout analysis.
3.  **Project Knowledge Cache**: Specialized vector store for documentation.
4.  **Code Summarization**: Persistent, AI-generated summaries.
5.  **Local History**: Track granular file changes and maintain local changelogs.
6.  **Safe Refactoring**: AST-based renaming, extraction, and moves.
7.  **Multi-Language & Multi-Project**: Plugin architecture; workspace support.

- Language: **Go**
- MCP library: `github.com/modelcontextprotocol/go-sdk/mcp`

## PROJECT STRUCTURE

- `cmd/server/main.go` → Entrypoint.
- `internal/core`
  - `internal/core/workspace` → Multi-project manager.
  - `internal/core/scheduler` → Background task scheduler.
- `internal/indexer`
  - `internal/indexer/pipeline.go` → Orchestrates indexing.
  - `internal/indexer/summarizer.go` → Generates summaries.
  - `internal/indexer/arch.go` → Architecture analysis logic.
- `internal/store/store.go` → SQLite + `sqlite-vec` abstraction.
- `internal/parser` → **Plugin System** (`GoParser`, `TSParser`, `RustAnalyzer`).
- `internal/analysis` → Graph building and complexity metrics.
- `internal/refactor/refactor.go` → AST transformations.
- `internal/history/history.go` → Local version control.
- `internal/watcher/watcher.go` → `fsnotify` loop.
- `internal/tools/*.go` → MCP tool handlers.

## PERSISTENT STORAGE DESIGN

**Engine**: SQLite (via `mattn/go-sqlite3` w/ CGO or `sqlite-vec`).
**Location**: `~/.mcp-project-indexer/{project_id}.db`

### Tables

1.  **`files`**: Paths, metadata, complexity, last_summary_hash.
2.  **`file_summaries`**: AI summaries.
3.  **`chunks`**: Text chunks.
4.  **`vec_code`**: Code embeddings.
5.  **`vec_docs`**: Doc embeddings.
6.  **`symbols`**: Definition index.
7.  **`references`**: Graph edges (`source`, `target`, `kind`).
8.  **`history`**: Local change tracking.

## FEATURES & TOOLS

### 1. Graph Analysis (Code Flow)

- **`get_call_graph`**: Find what functions a specific function calls (Direct dependencies).
- **`get_reverse_call_graph`**: Find who calls this function (Impact analysis).
- **`get_import_graph`**: Show file/package dependency tree.
- **`get_symbol_references`**: Find all usages of a struct/interface/field.
- **`get_symbol_definition`**: Jump to definition (file + line + signature).

### 2. Architecture & Summarization

- **`get_architecture_map`**: Auto-analyze project layout (e.g., `cmd`, `internal`, `pkg`) and describe the high-level responsibilities based on file path patterns and content summaries.
- **`get_file_summary`**, **`get_directory_summary`**, **`get_project_summary`**.

### 3. Knowledge Cache (Docs)

- **`search_project_docs`**: Semantic search for READMEs, configs, non-code files.

### 4. History & Changelogs

- **`get_file_history`**, **`get_change_log`**.

### 5. Standard Search & Index management

- **`search_code`**, **`search_files`**, **`search_semantic`**.
- **`init_index`**, **`refresh_index`**, **`list_files`**.
- **`schedule_refresh`**, **`pause_refresh`**.

### 6. File Ops & Refactoring

- **`read_file`**, **`write_file`**, **`append_file`**, **`patch_file`**, **`delete_file`**, **`move_file`**.
- **`rename_symbol`**, **`extract_to_file`**, **`move_symbol`**.
- **`get_code_metrics`**.

### 7. Multi-Project

- **`list_projects`**, **`switch_project`**, **`remove_project_index`**.

## MCP TOOLS (Selected Examples)

### Graph Tools

```jsonc
{
  "name": "get_call_graph",
  "inputSchema": {
    "type": "object",
    "properties": {
      "symbol": { "type": "string" },
      "file_path": { "type": "string" }, // Context
      "depth": { "type": "integer" }
    }
  }
}
```

### Architecture Map

```jsonc
{
  "name": "get_architecture_map",
  "inputSchema": {
    "type": "object",
    "properties": {
      "project_id": { "type": "string" }
    }
  }
}
```

_Output_: Returns a tree or map:

```json
{
  "/cmd/api": "Entrypoint HTTP Server",
  "/internal/service": "Business Logic",
  "/internal/repo": "Data Access Layer"
}
```

## IMPLEMENTATION STRATEGY

1.  **Phase 1: Foundation**: Storage (SQLite), Indexer Pipeline, Watcher, Basic Tools.
2.  **Phase 2: Intelligence**: Parsers (Go AST), Symbol Indexing, Vectors (Embeddings).
3.  **Phase 3: Graphs & Arch**: Graph builder implementation, Architecture heuristic.
4.  **Phase 4: Refactor & History**: AST Refactoring tools, History logger.

- **Embeddings**: Abstraction `Embedder`.
- **Parsing**: Language plugins.
