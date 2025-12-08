# Task: Implement Context Plus (MCP Server)

## Phase 1: Foundation

- [x] Initialize Go module & Project Structure (`cmd`, `internal`, `pkg`) <!-- id: 1 -->
- [x] Implement `internal/store`: Database Setup (SQLite + Schema) <!-- id: 2 -->
- [x] Implement `internal/fs`: Safe file operations & path normalization <!-- id: 3 -->
- [x] Implement `internal/indexer`: Basic Text Indexer (Files & Chunks) <!-- id: 4 -->
- [x] Implement `internal/watcher`: File system watcher (fsnotify) <!-- id: 5 -->
- [x] Implement Basic MCP Tools (`init`, `read`, `write`, `list`, `search_text`) <!-- id: 6 -->

## Phase 2: Intelligence

- [ ] Implement `internal/parser`: Go AST Parser Plugin <!-- id: 8 -->
- [ ] Implement `sqlite-vec` integration for Embeddings <!-- id: 9 -->
- [ ] Implement Symbol Indexing (Defs & Refs) <!-- id: 10 -->
- [ ] Implement Semantic Search Tool <!-- id: 11 -->

## Phase 3: Graphs & Architecture

- [ ] Implement Graph Builder (Call/Import/Reverse) <!-- id: 13 -->
- [ ] Implement Architecture Mapper (`get_architecture_map`) <!-- id: 14 -->
- [ ] Implement Graph Tools (`get_call_graph`, etc.) <!-- id: 15 -->

## Phase 4: Refactoring & Extras

- [ ] Implement `internal/history`: Local Changelog <!-- id: 17 -->
- [ ] Implement Refactoring Tools (`rename`, `move`, `extract`) <!-- id: 18 -->
- [ ] Implement Code Metrics & Summarization <!-- id: 19 -->
