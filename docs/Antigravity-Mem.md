# 🚀 PROMPT: Build Antigravity-Mem in Context-Plus

**Role**: Senior Go Engineer (Backend).
**Objective**: Build "Antigravity-Mem" — an automated, agent-centric shadow memory engine integrated directly into the `context-plus` server.
**Context**: This is an extension of the current `context-plus` repository. We want to move from simple manual memory (KV store) to an automated system that watches dev activity and summarizes it into searchable semantic observations.

---

## 1. Technology Stack (Current Project)

- **Backend**: Go 1.24+ (Generic, High Performance).
- **Package Manager**: `pnpm` (for any JS/Web-related tools).
- **Database**: SQLite (managed via `internal/store`).
- **Vector Search**: Manual vector similarity (using `BLOB` storage and existing `Embedder` interface).
- **Communication**: MCP (Model Context Protocol) via `github.com/modelcontextprotocol/go-sdk`.
- **LLM**: OpenAI API (existing `internal/embeddings`) or custom completion logic.
- **Frontend**: Svelte 5 (already in `web/` directory or to be initialized).

---

## 2. Core Architecture Extension

Integrate these components into the existing `internal/` package structure:

1.  **Ingest Pipeline (Internal Watcher)**:
    - Extend `internal/watcher` or `internal/git` to capture granular code changes (diffs).
    - Watch for "Artifacts": `*.md` tasks/plans, and specified documentation folders.
    - **Filter**: Exclude patterns in `.antimemignore` or commit messages with `<private>`.
2.  **Processing Engine (Memory Brain)**:
    - Located in `internal/memory` (New package).
    - Uses LLM to compress raw diffs into structured "Observations".
    - **Auto-Summary**: Updates a root `PROJECT_HISTORY.md` file with a human-readable timeline.
3.  **Persistence Layer (Store Extension)**:
    - Add tables to `internal/store/schema.go` for `memory_sessions` and `memory_observations`.
4.  **Integration Layer (MCP Tooling)**:
    - Expose tools via `internal/tools/memory_handlers.go`.

---

## 3. Database Schema (SQLite)

Update `internal/store/schema.go` with:

```sql
-- Sessions to group related agent activities
CREATE TABLE IF NOT EXISTS memory_sessions (
    id TEXT PRIMARY KEY, -- UUID
    project_path TEXT NOT NULL,
    session_name TEXT,
    started_at INTEGER DEFAULT (strftime('%s', 'now')),
    ended_at INTEGER
);

-- Advanced Observations
CREATE TABLE IF NOT EXISTS memory_observations (
    id TEXT PRIMARY KEY,
    session_id TEXT,
    type TEXT NOT NULL,       -- 'bugfix', 'decision', 'architecture', 'refactor'
    tags TEXT,               -- JSON array or comma-separated
    title TEXT NOT NULL,
    narrative TEXT,          -- AI-compressed summary
    raw_data TEXT,           -- Original diff/log snippet
    embedding BLOB,          -- Vector data
    token_count INTEGER,
    created_at INTEGER DEFAULT (strftime('%s', 'now')),
    FOREIGN KEY(session_id) REFERENCES memory_sessions(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_obs_type ON memory_observations(type);
```

---

## 4. MCP Tools Expansion

Register these tools in `internal/tools/memory_handlers.go`:

- `search_advanced_memory`: Hybrid search (Semantic + FTS on narrative).
- `get_project_timeline`: Retrieve the chronological history from `memory_observations`.
- `checkpoint_memory`: Manually trigger a "Memory Consolidation" (LLM summary) of recent unindexed changes.

---

## 5. Implementation Plan (Context-Plus Integration)

Execute in order. **Stop after each step to confirm.**

**Phase 1: Database & Model Refactoring**

1.  Update `internal/store/schema.go` with the new tables.
2.  Update `internal/store/models.go` to include `MemorySession` and `Observation` structs.
3.  Implement CRUD and Vector Search methods in `internal/store/store.go`.

**Phase 2: Ingestion & Diff Extraction**

1.  Create `internal/memory/ingest.go`.
2.  Implement logic to poll `internal/git` for new commits/diffs since the last indexed state.
3.  Implement "Artifact Watcher" to read recent changes in `docs/` and `.agent/`.

**Phase 3: The Brain (LLM Summarization)**

1.  Create `internal/memory/processor.go`.
2.  Implement LLM prompt logic: "Summarize this diff: [diff]. Extract: type, tags, title, narrative."
3.  Implement `SyncProjectHistory()`: Logic to write the top 10 recent observations into `PROJECT_HISTORY.md`.

**Phase 4: Tooling & Delivery**

1.  Add Handlers to `internal/tools/memory_handlers.go`.
2.  Implement `HandleSearchAdvancedMemory`.
3.  Register tools in `internal/tools/handlers.go`.
