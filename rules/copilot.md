## Context Plus – Rules for Copilot / Other LLM Tools

These guidelines apply when **GitHub Copilot** or other LLM-based assistants call `context-plus` indirectly (e.g., via an integration service).

### Role of Context Plus

- Use Context Plus as the **backend for project intelligence**:
  - Indexing & search.
  - Architecture/graph queries.
  - Security and quality scans.
  - Token-optimized context packing.

### Recommended Call Sequence

1. On new repo:
   - Call `init_index` once with a stable `project_id`.
2. Before deep reasoning:
   - Call `get_relevant_context` (or `optimize_context_for_query`) using the user’s question as `query`.
3. Before large edits:
   - Call `get_import_graph` and `get_dependency_impact` for impacted packages/modules.
4. Periodically:
   - Refresh with `get_change_log`, `analyze_git_history`, `scan_security_issues`.

### Token & Performance Guidelines

- Avoid fetching entire files unless strictly necessary.
- Prefer:
  - `search_text` or `search_semantic` → to locate code.
  - `get_relevant_context` → to assemble a compact, annotated bundle of code.
- Use `compress_code` for large files that must be shown in context.
- Use `estimate_token_cost` when orchestrator must enforce hard context limits.

### Safety & Quality

- Run `scan_security_issues` and `detect_hardcoded_secrets` on:
  - New code introduced by AI.
  - High-risk paths (auth, DB, network).
- Use `find_similar_code` and `get_clone_groups` before auto-generating big refactors to avoid duplication.

### Integration Notes

- The orchestrator service should:
  - Maintain a mapping from repository → `project_id`.
  - Handle retries and transient failures around DB or file system.
  - Surface summarized results (not raw DB rows) back to Copilot/LLM.

