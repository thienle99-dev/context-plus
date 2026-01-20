# E2E Workflows for Context Plus

This document defines standard end-to-end workflows for different AI coding clients.

## Claude Desktop

### 1. Debug Bug Workflow

**Goal**: Identify and fix a bug in the codebase

**Steps**:

1. `init_index` - Initialize project indexing
2. `search_text` - Search for error messages or symptoms
3. `get_symbol_references` - Find all usages of problematic symbol
4. `get_diagnostics` - Get LSP diagnostics for affected files
5. `read_file` - Read the buggy file
6. `edit_file` - Apply fix
7. `run_tests` - Verify fix

**Tools Used**: init_index, search_text, get_symbol_references, get_diagnostics, read_file, edit_file, run_tests

### 2. Refactor Function Workflow

**Goal**: Refactor a function while maintaining all references

**Steps**:

1. `get_symbol_references` - Find all usages
2. `get_dependency_impact` - Assess impact
3. `read_file` - Read current implementation
4. `edit_file` - Refactor implementation
5. `multi_file_operation` - Update all call sites
6. `run_tests` - Verify refactoring

**Tools Used**: get_symbol_references, get_dependency_impact, read_file, edit_file, multi_file_operation, run_tests

### 3. Security Review Workflow

**Goal**: Perform comprehensive security audit

**Steps**:

1. `scan_security_issues` - Full security scan
2. `detect_hardcoded_secrets` - Find secrets
3. `check_sql_injection` - Check SQL injection risks
4. `analyze_dependency_vulnerabilities` - Check dependencies
5. `check_license_compliance` - Verify licenses
6. `get_audit_logs` - Review recent changes

**Tools Used**: scan_security_issues, detect_hardcoded_secrets, check_sql_injection, analyze_dependency_vulnerabilities, check_license_compliance

## Cursor

### 1. Jump In Workflow

**Goal**: Quickly understand a new codebase

**Steps**:

1. `init_index` - Initialize
2. `summarize_codebase` - Get overview
3. `get_architecture_map` - Understand structure
4. `get_relevant_context` - Get context for current task

**Tools Used**: init_index, summarize_codebase, get_architecture_map, get_relevant_context

### 2. Quick Fix Workflow

**Goal**: Make a quick targeted fix

**Steps**:

1. `search_text` - Find the issue
2. `get_hover_info` - Understand symbol
3. `edit_file` - Apply fix
4. `get_diagnostics` - Verify no errors

**Tools Used**: search_text, get_hover_info, edit_file, get_diagnostics

### 3. Guided Refactor Workflow

**Goal**: Refactor with AI assistance

**Steps**:

1. `suggest_refactoring` - Get refactoring suggestions
2. `get_code_metrics` - Assess complexity
3. `find_similar_code` - Find duplication
4. `batch_execute_tools` - Apply multiple edits
5. `run_tests` - Verify

**Tools Used**: suggest_refactoring, get_code_metrics, find_similar_code, batch_execute_tools, run_tests

## Antigravity/Codex

### 1. Indexing + Audit Pipeline

**Goal**: Full project indexing and security audit

**Steps**:

1. `init_index` - Initialize with central DB
2. `checkpoint_memory` - Process recent commits
3. `scan_security_issues` - Security scan
4. `get_code_metrics` - Collect metrics
5. `get_agent_metrics` - Review tool usage
6. `get_audit_logs` - Review audit trail

**Tools Used**: init_index, checkpoint_memory, scan_security_issues, get_code_metrics, get_agent_metrics

## GitHub Copilot

### 1. Pre-flight Analysis Workflow

**Goal**: Analyze before generating code

**Steps**:

1. `get_relevant_context` - Get context
2. `get_architecture_map` - Understand structure
3. `get_code_metrics` - Check complexity
4. `get_diagnostics` - Check for errors
5. [Generate code with Copilot]
6. `run_linter` - Verify code quality

**Tools Used**: get_relevant_context, get_architecture_map, get_code_metrics, get_diagnostics, run_linter

## Meta Tools for Efficiency

### Batch Operations

Use `batch_execute_tools` when you need to:

- Read multiple files
- Run multiple searches
- Apply multiple edits

### Parallel Operations

Use `multi_file_operation` when you need to:

- Process many files concurrently
- Scan multiple files for security
- Read multiple files in parallel

### Workflow Execution

Use `execute_workflow` when you have:

- A predefined sequence of tools
- A repeatable process
- A complex multi-step operation

## Tool Selection Guide

### When to use `get_relevant_context` vs `optimize_context_for_query`

- **get_relevant_context**: When you have a specific query and need focused context
- **optimize_context_for_query**: When you need to reduce token usage for a large context

### When to batch vs multi-file vs parallel search

- **batch_execute_tools**: Sequential operations on different tools
- **multi_file_operation**: Same operation on multiple files concurrently
- **parallel_search**: Multiple search queries executed in parallel

### When to use memory tools

- **store_memory**: Save important facts or decisions
- **checkpoint_memory**: Process git history for context
- **search_advanced_memory**: Query historical observations
- **log_decision**: Record architectural decisions (ADR)
