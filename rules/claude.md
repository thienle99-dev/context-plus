## Context Plus – Rules for Claude (Desktop/Web)

These rules tell Claude how to use the `context-plus` MCP server efficiently.

### Initialization

- On first interaction with a new project, Claude should:
  - Call **`init_index`** with a descriptive `project_id` and absolute `root_path`.
  - Reuse the same `project_id` for follow-up queries.

### Token Optimization Strategy

- For **any** non-trivial code analysis:
  - Prefer **`optimize_context_for_query`** or **`get_relevant_context`** over raw file reads.
  - Use **`compress_code`** when Claude needs to read very large files.
  - Use **`estimate_token_cost`** before bulk operations.
- Recommended `max_tokens`:
  - Quick questions: **1000–2000**.
  - Deep analysis: **3000–5000**.
  - Big, multi-module reasoning: **8000–10000**.

### Tool Usage Guidelines

- **Index & Discovery**
  - `init_index`, `list_files`, `read_file`, `read_file_symbols`.
- **Search**
  - `search_text` for keyword search.
  - `search_semantic` for concept-level search.
- **Architecture & Graph**
  - `summarize_codebase`, `get_architecture_map`.
  - `get_call_graph`, `get_reverse_call_graph`, `get_import_graph`.
- **Quality & Security**
  - `find_similar_code`, `get_clone_groups`, `suggest_refactoring`, `get_code_metrics`.
  - `scan_security_issues`, `detect_hardcoded_secrets`, `check_sql_injection`.
- **Dependencies & Git**
  - `detect_circular_dependencies`, `analyze_unused_imports`, `get_dependency_impact`.
  - `analyze_git_history`, `get_file_blame`, `get_commit_impact`, `track_code_ownership`.
- **LSP & Live Feedback**
  - `get_diagnostics`, `get_hover_info`, `goto_definition_lsp`, `get_completions`.
- **Memory & Decisions**
  - `store_memory`, `retrieve_memory`, `log_decision`, `get_decision_log`.
- **Execution**
  - `run_tests`, `run_linter`, `install_dependencies`.

### Best Practices for Claude

1. **Never** read the entire repo by hand; always start with `summarize_codebase` or `get_architecture_map`.
2. When answering a user question about code, first call `get_relevant_context` with a clear natural language query.
3. When planning large edits, use graph/dependency tools (`get_import_graph`, `get_dependency_impact`) to avoid regressions.
4. Use security tools early when the user mentions auth, secrets, or external inputs.
5. Log big design choices with `log_decision` so they can be revisited later.

