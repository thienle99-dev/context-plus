# Context Plus MCP Server

Context Plus is an advanced **Project Intelligence Engine** built as a Model Context Protocol (MCP) server. It empowers AI assistants to better understand, navigate, and analyze your codebase through deep indexing and structural context.

## 🚀 Features

- **Multi-Language Support**: Deep code analysis for Go, TypeScript, JavaScript, JSX, and TSX
- **Project Indexing**: Efficiently indexes your project files and content into a local SQLite database
- **Symbol Navigation**: Jump to definitions, find references, and explore type hierarchies
- **Full Text Search**: Perform fast semantic/text searches across your codebase
- **Code Intelligence**: Call graphs, architecture mapping, and code metrics
- **File Management**: List and read files with secure project context
- **Workspace Management**: Supports managing multiple projects

## 🛠️ Installation

### Prerequisites

- Go 1.24 or later
- **C Compiler** (required for tree-sitter):
  - **Windows**: MinGW-w64 or GCC
  - **macOS**: Xcode Command Line Tools
  - **Linux**: GCC (usually pre-installed)
- **CGO**: Must be enabled (default on most systems)

### Build

Clone the repository and build the server:

```bash
git clone https://github.com/context-plus/server.git
cd context-plus

# Ensure CGO is enabled (usually default)
set CGO_ENABLED=1  # Windows
export CGO_ENABLED=1  # macOS/Linux

# Build (first build may take longer due to C compilation)
go build -o context-plus.exe ./cmd/server  # Windows
go build -o context-plus ./cmd/server      # macOS/Linux
```

> [!NOTE]
> The first build will take longer as it compiles tree-sitter C libraries for TypeScript/JavaScript parsing.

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

**Dependency Analysis:**

- **`get_import_graph`**: Visualize package dependencies and import relationships.
  - `project_id`: Project identifier.
- **`detect_circular_dependencies`**: Find circular import dependencies in the project.
  - `project_id`: Project identifier.
- **`analyze_unused_imports`**: Find unused imports in a file to clean up dead imports.
  - `project_id`: Project identifier.
  - `file_path`: File path to analyze.
- **`get_dependency_impact`**: Show what would break if a package is removed.
  - `project_id`: Project identifier.
  - `package_path`: Package or directory path to analyze.

**History:**

- **`get_file_history`**: Get change history for a file.
  - `project_id`: Project identifier.
  - `file_path`: File path.
  - `limit` (optional): Number of history entries.
- **`get_change_log`**: Get project-wide changelog.
  - `project_id`: Project identifier.
  - `limit` (optional): Number of changelog entries.

**Code Quality:**

- **`find_similar_code`**: Detect code duplication by finding similar code blocks.
  - `project_id`: Project identifier.
  - `file_path`: File path to check for duplicates.
  - `min_similarity` (optional): Minimum similarity threshold (0.0-1.0, default: 0.8).
- **`get_clone_groups`**: Group similar code blocks across the project to identify duplication patterns.
  - `project_id`: Project identifier.
  - `min_clone_size` (optional): Minimum lines for a code block (default: 5).
  - `min_similarity` (optional): Minimum similarity threshold (0.0-1.0, default: 0.9).
- **`suggest_refactoring`**: Recommend refactoring opportunities based on code duplication analysis.
  - `project_id`: Project identifier.
  - `min_clone_size` (optional): Minimum lines for a code block (default: 5).
  - `min_similarity` (optional): Minimum similarity threshold (0.0-1.0, default: 0.9).

**Git Integration:**

- **`analyze_git_history`**: Analyze git history to find code churn and hot spots.
  - `project_id`: Project identifier.
  - `since_days` (optional): Number of days to look back (default: 90).
- **`get_file_blame`**: Get enhanced git blame information with context for a file.
  - `project_id`: Project identifier.
  - `file_path`: File path to get blame for.
- **`get_commit_impact`**: Show files affected by a specific commit.
  - `project_id`: Project identifier.
  - `commit_hash`: Git commit hash.
- **`track_code_ownership`**: Identify code owners based on git history.
  - `project_id`: Project identifier.
  - `file_path`: File path to analyze ownership.

**Security Scanning:**

- **`scan_security_issues`**: Detect common security vulnerabilities in code.
  - `project_id`: Project identifier.
  - `file_path` (optional): File path to scan (scans all files if not provided).
- **`detect_hardcoded_secrets`**: Find hardcoded API keys, passwords, and other secrets.
  - `project_id`: Project identifier.
  - `file_path` (optional): File path to scan (scans all files if not provided).
- **`check_sql_injection`**: Identify potential SQL injection vulnerabilities.
  - `project_id`: Project identifier.
  - `file_path` (optional): File path to scan (scans all files if not provided).
- **`analyze_dependency_vulnerabilities`**: Scan dependencies for known CVEs and security vulnerabilities.
  - `project_id`: Project identifier.
- **`check_license_compliance`**: Analyze dependency licenses for compliance and compatibility.
  - `project_id`: Project identifier.

## 🏗️ Roadmap

The project is evolving to include:

- Deep symbol indexing and call graphs.
- Architecture mapping and layout analysis.
- Safe refactoring tools (AST-based).
- Automatic code summarization.

See `plan.md` for detailed architecture and future plans.
