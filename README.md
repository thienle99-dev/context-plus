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

- **`init_index`**: Initialize and index a new project root.
  - `root_path`: Absolute path to the project directory.
  - `project_id`: Unique identifier for the project.
- **`list_files`**: List all files within an indexed project.
  - `project_id`: Project identifier.
- **`read_file`**: Read the content of a specific file.
  - `project_id`: Project identifier.
  - `path`: Relative or absolute path of the file.
- **`search_text`**: Search for code snippets or text within the project.
  - `project_id`: Project identifier.
  - `query`: Text to search for.

## 🏗️ Roadmap

The project is evolving to include:

- Deep symbol indexing and call graphs.
- Architecture mapping and layout analysis.
- Safe refactoring tools (AST-based).
- Automatic code summarization.

See `plan.md` for detailed architecture and future plans.
