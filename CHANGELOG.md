# Changelog

All notable changes to Context Plus will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-01-20

### Added

- **Core Features**
  - Project indexing with support for Go, TypeScript, JavaScript, Python, and more
  - Full-text search across codebase
  - Symbol references and definitions tracking
  - LSP integration for diagnostics, hover info, completions, and go-to-definition
  - File operations (read, write, edit, delete, move)
- **Analysis & Intelligence**
  - Code metrics (complexity, LOC, function metrics)
  - Dependency analysis (import graphs, circular dependencies, unused imports)
  - Git history analysis (file history, blame, commit impact, code ownership)
  - Architecture mapping and codebase summarization
  - Similar code detection and refactoring suggestions
- **Security & Hardening**
  - Security scanning (hardcoded secrets, SQL injection, XSS)
  - Dependency vulnerability analysis
  - License compliance checking
  - Audit logging for sensitive operations
  - API authentication and rate limiting
  - File system sandboxing
- **Memory & Context**
  - Observation storage and retrieval
  - Semantic search with embeddings
  - Checkpoint memory from git history
  - Decision logging (ADR)
  - Project timeline tracking
  - Context optimization and compression
- **Efficiency Tools**
  - Batch tool execution
  - Multi-file operations
  - Parallel search
  - Workflow execution
  - Query planning and cost estimation
  - Result caching and chaining
  - Auto-retry with fallback
- **Agent Analytics**
  - Tool usage metrics (call counts, errors, latency p50/p90/p99)
  - Retry and token limit tracking
  - `get_agent_metrics` tool for monitoring
- **Production Readiness**
  - Config profiles (dev/local/prod)
  - Graceful shutdown handling
  - Server status and health monitoring
  - Versioning and changelog
  - Standardized error model with hints
  - Fallback modes for missing dependencies
- **Documentation**
  - E2E workflow documentation for Claude, Cursor, Antigravity, Copilot
  - Auto-generation of .cursorrules and TOOLS.md
  - Comprehensive tool reference

### Changed

- Standardized logging using internal logger package
- Added GoDoc comments to core types and functions

### Security

- Implemented audit logging for file operations and security scans
- Added sandboxing for file system operations
- Rate limiting and authentication support

## [Unreleased]

### Planned

- Enhanced LSP features (rename, code actions)
- More language support
- Performance optimizations
- Advanced caching strategies
- Distributed indexing support

---

## Version History

- **0.1.0** - Initial release with core features, security, and production hardening
