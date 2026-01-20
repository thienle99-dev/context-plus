# Context Plus MCP Server

![Version](https://img.shields.io/badge/version-0.1.0-blue.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)
![Go](https://img.shields.io/badge/go-1.24+-00ADD8.svg)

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

### Antigravity / Codex: Add as a Skill

You can expose this MCP server to **Antigravity / Codex** as a skill.

1. **Build the binary** (see build section above) and note the absolute path, for example:

   ```text
   C:\Users\HP\Documents\ps\context-plus\context-plus.exe
   ```

2. **Create a new skill directory** under your Codex skills folder (example):

   ```text
   %CODEX_HOME%\\skills\\context-plus\\
   ```

3. **Define the skill manifest** (for example `skill.json`) pointing to the MCP server:

   ```json
   {
     "name": "context-plus",
     "type": "mcp",
     "command": "C:\\\\Users\\\\HP\\\\Documents\\\\ps\\\\context-plus\\\\context-plus.exe",
     "args": [],
     "description": "Project Intelligence Engine: indexing, search, code graphs, security, and context optimization.",
     "categories": ["code-intel", "search", "security", "context-optimization"]
   }
   ```

4. **Reload / restart Antigravity** so it discovers the new skill, then enable the `context-plus` skill in your workspace.

## 📖 Usage Guide

### Quick Start Workflow

1. **Initialize Your Project**

   ```json
   {
     "tool": "init_index",
     "arguments": { "project_id": "my-app", "root_path": "/absolute/path" }
   }
   ```

2. **Understand the Codebase**

   ```json
   { "tool": "summarize_codebase", "arguments": { "project_id": "my-app" } }
   ```

3. **Get Relevant Context** (Token-Optimized)
   ```json
   {
     "tool": "get_relevant_context",
     "arguments": {
       "project_id": "my-app",
       "query": "authentication",
       "max_tokens": 2000
     }
   }
   ```

### Best Practices

#### ✅ DO

- **Always initialize first** - Run `init_index` before using other tools
- **Use context optimization** - Use `optimize_context_for_query` or `get_relevant_context` for large queries
- **Estimate costs** - Run `estimate_token_cost` before processing many files
- **Match tool to task** - Use specific tools for specific purposes (see categories below)

#### ❌ DON'T

- **Don't read all files manually** - Use `get_relevant_context` instead
- **Don't skip initialization** - Always run `init_index` first
- **Don't ignore token limits** - Use optimization tools to reduce token usage by 40-70%
- **Don't use wrong tools** - Check the tool categories below

### Common Workflows

**Understanding New Codebase:**

```
1. init_index → 2. summarize_codebase → 3. get_architecture_map → 4. get_relevant_context
```

**Security Audit:**

```
1. scan_security_issues → 2. detect_hardcoded_secrets → 3. check_sql_injection → 4. analyze_dependency_vulnerabilities
```

**Code Quality Analysis:**

```
1. find_similar_code → 2. get_clone_groups → 3. suggest_refactoring → 4. get_code_metrics
```

**Dependency Analysis:**

```
1. get_import_graph → 2. detect_circular_dependencies → 3. analyze_unused_imports
```

### Token Optimization Tips

- **Set appropriate budgets:**
  - Quick questions: 1000-2000 tokens
  - Detailed analysis: 3000-5000 tokens
  - Comprehensive: 8000-10000 tokens

- **Use compression levels:**
  - `minimal` (20-30% savings) - Remove comments
  - `moderate` (40-50% savings) - + normalize whitespace
  - `aggressive` (60-70% savings) - + remove debug code

- **Estimate before processing:**
  ```json
  { "tool": "estimate_token_cost", "arguments": { "project_id": "my-app" } }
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

**Context Optimization:**

- **`optimize_context_for_query`**: Optimize code context for LLM queries by filtering relevant code and reducing tokens.
  - `project_id`: Project identifier.
  - `query`: Query or question about the code.
  - `file_paths` (optional): List of file paths to consider.
  - `max_tokens` (optional): Maximum token budget (default: 4000).
  - `optimization_level` (optional): Compression level - minimal, moderate, aggressive (default: moderate).
- **`summarize_codebase`**: Generate a hierarchical summary of the codebase structure.
  - `project_id`: Project identifier.
  - `directory` (optional): Directory path to summarize.
- **`get_relevant_context`**: Get most relevant code context for a query within token budget.
  - `project_id`: Project identifier.
  - `query`: Query or question about the code.
  - `max_tokens` (optional): Maximum token budget (default: 2000).
- **`compress_code`**: Compress code by removing comments and whitespace to reduce tokens.
  - `project_id`: Project identifier.
  - `file_path`: File path to compress.
  - `compression_level` (optional): Compression level - minimal, moderate, aggressive (default: moderate).
- **`estimate_token_cost`**: Estimate token count and cost for code content.
  - `project_id`: Project identifier.
  - `file_paths` (optional): List of file paths to estimate.

**LSP Code Intelligence:**

- **`get_diagnostics`**: Get real-time compiler errors and warnings (requires `gopls` / `tsserver`).
  - `project_id`: Project identifier.
  - `file_path`: File path to check.
- **`get_hover_info`**: Get documentation and type info for symbol under cursor.
  - `project_id`, `file_path`, `line`, `character`.
- **`goto_definition_lsp`**: Precise jump to definition.
  - `project_id`, `file_path`, `line`, `character`.
- **`get_completions`**: Get context-aware code completions.
  - `project_id`, `file_path`, `line`, `character`.

**Memory & Context:**

- **`store_memory`**: Save permanent key-value context.
  - `key`, `value`, `category`.
- **`retrieve_memory`**: Retrieve saved context.
  - `key`.
- **`log_decision`**: Record an architectural decision (ADR).
  - `title`, `status`, `context`, `decision`, `consequences`.
- **`get_decision_log`**: List all recorded decisions.

**Local Execution:**

- **`run_tests`**: Execute project tests.
  - `project_id`, `dir_path` (optional).
- **`run_linter`**: Run static analysis tools.
  - `project_id`.
- **`install_dependencies`**: Install project dependencies.
  - `project_id`.

## 🏗️ Roadmap

The project is evolving to include:

- Deep symbol indexing and call graphs.
- Architecture mapping and layout analysis.
- Safe refactoring tools (AST-based).
- Automatic code summarization.

See `plan.md` for detailed architecture and future plans.

## 📚 Quick Reference Card

| Task                | Tool                       | Example                                                 |
| ------------------- | -------------------------- | ------------------------------------------------------- |
| **Initialize**      | `init_index`               | `{"project_id": "app", "root_path": "..."}`             |
| **Find code**       | `search_text`              | `{"query": "login"}`                                    |
| **Get context**     | `get_relevant_context`     | `{"query": "auth", "max_tokens": 2000}`                 |
| **Security scan**   | `scan_security_issues`     | `{"project_id": "app"}`                                 |
| **Find secrets**    | `detect_hardcoded_secrets` | `{"project_id": "app"}`                                 |
| **Find duplicates** | `find_similar_code`        | `{"file_path": "service.go"}`                           |
| **Dependencies**    | `get_import_graph`         | `{"project_id": "app"}`                                 |
| **Estimate cost**   | `estimate_token_cost`      | `{"project_id": "app"}`                                 |
| **Compress**        | `compress_code`            | `{"file_path": "...", "compression_level": "moderate"}` |
| **Summarize**       | `summarize_codebase`       | `{"project_id": "app"}`                                 |
| **LSP Hover**       | `get_hover_info`           | `{"line": 10, "character": 5}`                          |
| **Log Decision**    | `log_decision`             | `{"title": "Use SQLite", "status": "Accepted"}`         |
| **Run Tests**       | `run_tests`                | `{"project_id": "app"}`                                 |

## 🎯 Key Benefits

- ✅ **40-70% Token Reduction** with context optimization
- ✅ **Multi-Language Support** (Go, TypeScript, JavaScript, Python)
- ✅ **Comprehensive Security Scanning** (vulnerabilities, secrets, SQL injection, CVEs)
- ✅ **Code Quality Analysis** (duplication detection, refactoring suggestions)
- ✅ **Dependency Management** (import graphs, circular dependency detection)
- ✅ **Git Integration** (hot spots, blame, ownership tracking)
- ✅ **Smart Context Filtering** (relevance-based code retrieval)

## 📖 Additional Resources

- **Full Usage Guide:** See `.cursorrules` for Cursor IDE integration
- **Detailed Documentation:** See `CONTEXT_PLUS_GUIDE.md` for comprehensive examples
- **Implementation Details:** See `DEPENDENCY_ANALYSIS.md` for technical architecture

### Cursor IDE Rules Example

To get the best results in **Cursor**, add a rule block like this to your `.cursorrules`:

```markdown
# Context Plus MCP Server Rules

## Initialization

- Always run `init_index` before using other Context Plus tools
- Use absolute paths for `root_path`
- `project_id` should be descriptive (e.g., "my-app", "backend-service")

## Token Optimization (CRITICAL)

- For code analysis queries, ALWAYS use context optimization tools:
  - `optimize_context_for_query` – Smart filtering based on query
  - `get_relevant_context` – Retrieve only relevant code
  - `compress_code` – Reduce tokens by removing comments/whitespace
- Set appropriate `max_tokens` based on query complexity:
  - Quick questions: 1000–2000 tokens
  - Detailed analysis: 3000–5000 tokens
  - Comprehensive: 8000–10000 tokens
- Use `estimate_token_cost` before processing large file sets

## Best Practices

1. Initialize once per session
2. Use optimization for queries > 1000 tokens
3. Estimate costs before bulk operations
4. Match tool to task (see categories in README)
5. Use compression levels: minimal (30%), moderate (50%), aggressive (70%)
```

## 🤝 Contributing

Contributions are welcome! Please see the project structure and existing patterns before submitting PRs.

## 📄 License

Context Plus is authored and maintained by **Thien Le**  
Email: **chithien0909@gmail.com**

This project is licensed under the **MIT License**.  
See the `LICENSE` file for full terms.

Copyright © 2026 Thien Le.
