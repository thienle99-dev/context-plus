## Context Plus – Rules for Cursor

These rules are intended to be mirrored in your project-level `.cursorrules` so Cursor can drive the `context-plus` MCP server correctly.

### Initialization

- Always run **`init_index`** before using other Context Plus tools.
- Use **absolute paths** for `root_path`.
- `project_id` should be descriptive (e.g., `"my-app"`, `"backend-service"`).

### Token Optimization (CRITICAL)

- For code analysis queries, ALWAYS use context optimization tools:
  - **`optimize_context_for_query`** – Smart filtering based on query.
  - **`get_relevant_context`** – Retrieve only relevant code.
  - **`compress_code`** – Reduce tokens by removing comments/whitespace.
- Set appropriate `max_tokens` based on query complexity:
  - Quick questions: **1000–2000** tokens.
  - Detailed analysis: **3000–5000** tokens.
  - Comprehensive: **8000–10000** tokens.
- Use **`estimate_token_cost`** before processing large file sets.

### Tool Selection Guidelines

- **Code Understanding**
  - Project overview → `summarize_codebase`
  - Architecture → `get_architecture_map`
  - Find code → `search_text` or `get_symbol_references`
  - Read specific file → `read_file` or `read_file_symbols`
  - Optimized context → `get_relevant_context` + query

- **LSP Intelligence (High Precision)**
  - Quick Info → `get_hover_info`
  - Exact Definition → `goto_definition_lsp`
  - Real-time Errors → `get_diagnostics`
  - Auto-complete → `get_completions`

- **Security Analysis**
  - Vulnerabilities → `scan_security_issues`
  - Secrets/credentials → `detect_hardcoded_secrets`
  - SQL injection → `check_sql_injection`
  - Dependencies → `analyze_dependency_vulnerabilities`
  - Licenses → `check_license_compliance`

- **Code Quality**
  - Duplication → `find_similar_code`
  - Refactoring → `suggest_refactoring`
  - Complexity → `get_code_metrics`
  - Clone groups → `get_clone_groups`

- **Dependency Analysis**
  - Visualize → `get_import_graph`
  - Circular deps → `detect_circular_dependencies`
  - Unused imports → `analyze_unused_imports`
  - Impact analysis → `get_dependency_impact`

- **Git Analysis**
  - Hot spots → `analyze_git_history`
  - Blame → `get_file_blame`
  - Ownership → `track_code_ownership`
  - Commit impact → `get_commit_impact`

- **Memory & Decisions**
  - Store Fact → `store_memory`
  - Recall Fact → `retrieve_memory`
  - Log Decision → `log_decision` (ADR)
  - View History → `get_decision_log`

- **CI/CD & Execution**
  - Run Tests → `run_tests`
  - Lint Code → `run_linter`
  - Install Deps → `install_dependencies`

### Best Practices

1. Initialize once per session.
2. Use optimization for queries > 1000 tokens.
3. Estimate costs before bulk operations.
4. Match tool to task (see guidelines above).
5. Use compression levels: minimal (~30%), moderate (~50%), aggressive (~70%).

### Common Patterns

- **Understanding New Codebase**

  ```text
  1. init_index
  2. summarize_codebase
  3. get_architecture_map
  4. get_relevant_context (for specific areas)
  ```

- **Security Audit**

  ```text
  1. scan_security_issues
  2. detect_hardcoded_secrets
  3. check_sql_injection
  4. analyze_dependency_vulnerabilities
  ```

- **Refactoring Analysis**

  ```text
  1. find_similar_code
  2. get_clone_groups
  3. suggest_refactoring
  4. get_dependency_impact (before changes)
  ```

- **Precision Coding**

  ```text
  1. get_relevant_context (Understand)
  2. goto_definition_lsp (Verify locations)
  3. [Edit Code]
  4. get_diagnostics (Verify correctness)
  5. run_tests (Verify logic)
  ```

### DON'Ts

- ❌ Don't read all files manually – use `get_relevant_context`.
- ❌ Don't skip `init_index`.
- ❌ Don't ignore token limits – use optimization tools.
- ❌ Don't use the wrong tool for the task.
- ❌ Don't process large codebases without compression.

