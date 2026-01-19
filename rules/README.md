## Context Plus – Rules for AI Clients

This folder centralizes **usage rules and best practices** for different AI clients (Antigravity/Codex, Claude, Cursor, Copilot, ... ) when talking to the `context-plus` MCP server.

- **`cursor.md`**: Rules optimized for Cursor IDE (`.cursorrules` / in-project guidance).
- **`claude.md`**: Rules for Claude Desktop / Claude web when using the MCP server.
- **`antigravity.md`**: Rules for Antigravity / Codex skills.
- **`copilot.md`**: Generic rules for GitHub Copilot / other LLM tools that call Context Plus indirectly.

All client-specific rule files share the same **core principles**:

- Always **initialize** a project with `init_index` first.
- Always **optimize context** (`optimize_context_for_query`, `get_relevant_context`, `compress_code`, `estimate_token_cost`) for large queries.
- Use the **right tool for the right job** (search, graph, dependency, security, quality, memory, CI, ...).

