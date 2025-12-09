# Context Plus MCP Server

Context Plus is an advanced **Project Intelligence Engine** built as a Model Context Protocol (MCP) server. It empowers AI assistants to better understand, navigate, and analyze your codebase through deep indexing and structural context.

## 🚀 Features

- **Project Indexing**: Efficiently indexes your project files and content into a local SQLite database.
- **Full Text Search**: Perform fast semantic/text searches across your codebase.
- **File Management**: List and read files with secure project context.
- **Workspace Management**: Supports managing multiple projects.

## 🛠️ Installation

### Prerequisites

- Go 1.24 or later

### Build

Clone the repository and build the server:

```bash
git clone https://github.com/context-plus/server.git
cd context-plus
# On Windows, build explicitly with the .exe extension
go build -o context-plus.exe ./cmd/server
```

## 📖 Usage

### Configuration for Claude Desktop / IDEs

Add the following to your MCP client configuration (e.g., `claude_desktop_config.json`).
**Important**: Use double backslashes `\\` for paths in the JSON config.

```json
{
  "mcpServers": {
    "context-plus": {
      "command": "C:\\Users\\HP\\Documents\\ps\\context-plus\\context-plus.exe",
      "args": []
    }
  }
}
```

### Available Tools

Once connected, the following tools are available to the AI assistant:

**Project Management:**

- **`init_index`**: Initialize and index a new project root.
  - `root_path`: Absolute path to the project directory.
  - `project_id`: Unique identifier for the project.

**File Operations:**

- **`list_files`**: List all files within an indexed project.
  - `project_id`: Project identifier.
- **`read_file`**: Read the content of a specific file.
  - `project_id`: Project identifier.
  - `path`: Relative or absolute path of the file.
- **`read_file_symbols`**: Get all symbols defined in a file.
  - `project_id`: Project identifier.
  - `path`: File path.

**Search:**

- **`search_text`**: Search for code snippets or text within the project.
  - `project_id`: Project identifier.
  - `query`: Text to search for.
- **`search_semantic`**: Semantic code search using embeddings.
  - `project_id`: Project identifier.
  - `query`: Semantic search query.

**Symbol References & Navigation:**

- **`get_symbol_references`**: Find all usages of a symbol (function, struct, interface, variable).
  - `project_id`: Project identifier.
  - `symbol_name`: Name of the symbol to find references for.
  - `file_path` (optional): Context file path for disambiguation.
- **`get_symbol_definition`**: Jump to the definition of a symbol.
  - `project_id`: Project identifier.
  - `symbol_name`: Name of the symbol.
  - `context_file_path` (optional): Context file path.
- **`get_type_hierarchy`**: Show interface implementations and type relationships.
  - `project_id`: Project identifier.
  - `type_name`: Name of the type or interface.
- **`find_implementations`**: Find all types implementing an interface.
  - `project_id`: Project identifier.
  - `interface_name`: Name of the interface.

**Code Analysis:**

- **`get_call_graph`**: Get functions called by a specific function.
  - `project_id`: Project identifier.
  - `symbol_name`: Function name.
  - `file_path`: File containing the function.
  - `depth` (optional): Depth of call graph (default: 1).
- **`get_reverse_call_graph`**: Get functions that call a specific function.
  - `project_id`: Project identifier.
  - `symbol_name`: Function name.
  - `file_path`: File containing the function.
- **`get_architecture_map`**: Get project architecture overview.
  - `project_id`: Project identifier.
- **`get_code_metrics`**: Get code complexity metrics.
  - `project_id`: Project identifier.

**History:**

- **`get_file_history`**: Get change history for a file.
  - `project_id`: Project identifier.
  - `file_path`: File path.
  - `limit` (optional): Number of history entries.
- **`get_change_log`**: Get project-wide changelog.
  - `project_id`: Project identifier.
  - `limit` (optional): Number of changelog entries.

## 🏗️ Roadmap

The project is evolving to include:

- Deep symbol indexing and call graphs.
- Architecture mapping and layout analysis.
- Safe refactoring tools (AST-based).
- Automatic code summarization.

See `plan.md` for detailed architecture and future plans.
