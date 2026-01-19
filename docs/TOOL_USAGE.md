# Context Plus - Tool Usage Guide

This guide provides example prompts and use cases for all available MCP tools in Context Plus.

## Project Management Tools

### `init_index`

**Purpose**: Initialize and index a project for the first time.

**Example Prompts**:

- "Index this project at /path/to/my-project"
- "Initialize Context Plus for the current repository"
- "Start indexing the codebase in ~/projects/myapp"

**Parameters**:

- `root_path` (required): Absolute path to project root
- `project_id` (optional): Custom project identifier

**Example**:

```json
{
  "root_path": "/home/user/projects/myapp",
  "project_id": "myapp"
}
```

---

## File Operations Tools

### `list_files`

**Purpose**: List all indexed files in a project.

**Example Prompts**:

- "Show me all files in this project"
- "List all indexed files"
- "What files are in the index?"

**Parameters**:

- `project_id` (required): Project identifier

---

### `read_file`

**Purpose**: Read the content of a specific file.

**Example Prompts**:

- "Show me the content of main.go"
- "Read the file internal/store/store.go"
- "What's in the handlers.go file?"

**Parameters**:

- `project_id` (required): Project identifier
- `path` (required): File path (relative or absolute)

---

### `read_file_symbols`

**Purpose**: Get all symbols (functions, structs, interfaces) defined in a file.

**Example Prompts**:

- "What functions are defined in store.go?"
- "Show me all symbols in the handlers file"
- "List all structs and interfaces in models.go"

**Parameters**:

- `project_id` (required): Project identifier
- `path` (required): File path

**Example**:

```json
{
  "project_id": "myapp",
  "path": "internal/store/store.go"
}
```

---

## Search Tools

### `search_text`

**Purpose**: Search for text across all code chunks in the project.

**Example Prompts**:

- "Find all occurrences of 'UserRepository'"
- "Search for 'database connection' in the codebase"
- "Where is 'handleRequest' used?"

**Parameters**:

- `project_id` (required): Project identifier
- `query` (required): Search text

**Example**:

```json
{
  "project_id": "myapp",
  "query": "UserRepository"
}
```

---

### `search_semantic`

**Purpose**: Semantic search using embeddings (requires embedder configuration).

**Example Prompts**:

- "Find code related to authentication"
- "Search for database connection logic"
- "Find functions that handle HTTP requests"

**Parameters**:

- `project_id` (required): Project identifier
- `query` (required): Semantic query

**Note**: This tool requires an embedder to be configured in the Handler.

---

## Graph Analysis Tools

### `get_call_graph`

**Purpose**: Find what functions a specific function calls (direct dependencies).

**Example Prompts**:

- "What functions does InitProject call?"
- "Show me the call graph for HandleInitIndex"
- "What does the Parse function call?"

**Parameters**:

- `project_id` (required): Project identifier
- `symbol_name` (required): Function/method name
- `file_path` (required): File containing the symbol
- `depth` (optional): Depth of call graph (default: 1)

**Example**:

```json
{
  "project_id": "context-plus",
  "symbol_name": "InitProject",
  "file_path": "internal/core/workspace/manager.go",
  "depth": 1
}
```

**Use Cases**:

- Understanding function dependencies
- Analyzing code complexity
- Refactoring impact analysis

---

### `get_reverse_call_graph`

**Purpose**: Find what functions call a specific function (impact analysis).

**Example Prompts**:

- "What calls the NewStore function?"
- "Show me all callers of HandleInitIndex"
- "Which functions use the Parse method?"

**Parameters**:

- `project_id` (required): Project identifier
- `symbol_name` (required): Function/method name
- `file_path` (required): File containing the symbol

**Example**:

```json
{
  "project_id": "context-plus",
  "symbol_name": "NewStore",
  "file_path": "internal/store/store.go"
}
```

**Use Cases**:

- Impact analysis before refactoring
- Finding unused functions
- Understanding code usage patterns

---

### `get_architecture_map`

**Purpose**: Get an overview of the project architecture and directory structure.

**Example Prompts**:

- "Show me the project architecture"
- "What's the structure of this codebase?"
- "Give me an overview of the project organization"

**Parameters**:

- `project_id` (required): Project identifier

**Example**:

```json
{
  "project_id": "context-plus"
}
```

**Output Includes**:

- Directory paths
- Inferred purpose/description
- File count per directory
- Language distribution

**Use Cases**:

- Onboarding new developers
- Understanding project organization
- Documentation generation
- Architecture reviews

---

## Workflow Examples

### 1. Exploring a New Codebase

```
1. "Index this project at /path/to/project"
2. "Show me the project architecture"
3. "List all files in this project"
4. "What functions are defined in main.go?"
```

### 2. Understanding a Function

```
1. "What functions does HandleInitIndex call?"
2. "What calls HandleInitIndex?"
3. "Show me the content of handlers.go"
```

### 3. Refactoring Analysis

```
1. "Find all occurrences of 'OldFunctionName'"
2. "What calls OldFunctionName?"
3. "Show me all symbols in the affected file"
```

### 4. Code Search

```
1. "Search for 'database connection' in the codebase"
2. "Find code related to authentication" (semantic)
3. "What files contain 'UserRepository'?"
```

---

## Tips for Best Results

1. **Be Specific**: Include file paths when asking about specific symbols
2. **Use Relative Paths**: File paths can be relative to project root
3. **Project ID**: Use the same project_id across related queries
4. **Semantic Search**: Use natural language for semantic queries
5. **Graph Analysis**: Start with depth=1 for call graphs, increase if needed

---

## Common Use Cases

### Finding Unused Code

```
1. "What functions are defined in utils.go?"
2. For each function: "What calls [function_name]?"
3. Functions with no callers may be unused
```

### Understanding Dependencies

```
1. "What does InitProject call?" (direct dependencies)
2. "What calls InitProject?" (dependents)
3. Build dependency tree
```

### Code Navigation

```
1. "Search for 'HandleRequest'"
2. "Show me the file containing HandleRequest"
3. "What does HandleRequest call?"
```

### Architecture Review

```
1. "Show me the project architecture"
2. "List all files in internal/store"
3. "What symbols are in store.go?"
```

---

## Future Tools (Coming Soon)

- `get_import_graph`: File/package dependency analysis
- `get_symbol_references`: Find all usages of a struct/interface
- `get_symbol_definition`: Jump to definition
- `get_code_metrics`: Code complexity metrics
- `rename_symbol`: Safe refactoring
- `get_file_history`: Local change history
