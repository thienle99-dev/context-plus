## Context Plus – Rules for Antigravity / Codex Skills

Use these rules when wiring `context-plus` as a **Codex / Antigravity skill**.

### Skill Behavior Expectations

- Treat `context-plus` as the **single source of truth** for:
  - Project structure and summaries.
  - Code search (text + semantic).
  - Dependencies, graphs, and metrics.
  - Security and quality analysis.

### Initialization & Project Management

- When a workspace is first opened:
  - Call **`init_index`** with:
    - `project_id`: human-readable name for the workspace.
    - `root_path`: absolute filesystem path.
  - Store `project_id` in Antigravity workspace memory and reuse for all later calls.

### Context & Token Budget

- For **user questions about code**:
  - Prefer `get_relevant_context` with:
    - User’s question as `query`.
    - `max_tokens` based on Antigravity’s current model context window.
  - Optionally pre-filter files with `optimize_context_for_query` when the codebase is very large.
- Use `compress_code` to slim down large hot files before feeding them to the model.
- Use `estimate_token_cost` to decide if a given operation fits in the user’s token budget.

### Tool Usage Patterns

- **Understanding & Navigation**
  - `summarize_codebase`, `get_architecture_map`, `list_files`, `read_file`, `read_file_symbols`.
- **Search & Graph**
  - `search_text`, `search_semantic`, `get_call_graph`, `get_reverse_call_graph`, `get_import_graph`.
- **Safety & Quality**
  - `scan_security_issues`, `detect_hardcoded_secrets`, `check_sql_injection`.
  - `find_similar_code`, `get_clone_groups`, `suggest_refactoring`, `get_code_metrics`.
- **History & Ownership**
  - `get_file_history`, `get_change_log`, `analyze_git_history`, `track_code_ownership`.

### Best Practices inside a Skill

1. Cache `project_id` and avoid re-running `init_index` unless the root path changes.
2. Favor **few, high-signal tool calls** (e.g., `get_relevant_context`) over many small raw `read_file` calls.
3. When composing multi-step workflows (e.g., security audit or refactor), follow the patterns from the README (Security Audit, Refactoring Analysis, Precision Coding).
4. Propagate any important findings (e.g., security issues, large dependency cycles) back into Antigravity’s own memory system.

