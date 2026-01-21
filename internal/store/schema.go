package store

const schema = `
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS files (
    path TEXT PRIMARY KEY,
    hash TEXT,
    size INTEGER,
    mod_time INTEGER,
    language TEXT,
    loc INTEGER,
    complexity INTEGER,
    last_summary_hash TEXT
);

CREATE TABLE IF NOT EXISTS file_summaries (
    file_path TEXT PRIMARY KEY,
    summary TEXT,
    updated_at INTEGER,
    FOREIGN KEY(file_path) REFERENCES files(path) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS chunks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_path TEXT,
    start_line INTEGER,
    end_line INTEGER,
    text TEXT,
    FOREIGN KEY(file_path) REFERENCES files(path) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS vec_code (
    chunk_id INTEGER PRIMARY KEY,
    vector BLOB,
    FOREIGN KEY(chunk_id) REFERENCES chunks(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS vec_docs (
    file_path TEXT PRIMARY KEY,
    vector BLOB,
    FOREIGN KEY(file_path) REFERENCES files(path) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS symbols (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_path TEXT,
    name TEXT,
    kind TEXT,
    start_line INTEGER,
    end_line INTEGER,
    signature TEXT,
    doc TEXT,
    FOREIGN KEY(file_path) REFERENCES files(path) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS symbol_references (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_symbol_id INTEGER,
    target_symbol_id INTEGER,
    file_path TEXT,
    line INTEGER,
    kind TEXT,
    FOREIGN KEY(file_path) REFERENCES files(path) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_path TEXT,
    timestamp INTEGER,
    diff TEXT,
    author TEXT,
    action TEXT,
    FOREIGN KEY(file_path) REFERENCES files(path) ON DELETE CASCADE
);

-- Symbol indexes for fast lookups
CREATE INDEX IF NOT EXISTS idx_symbols_name ON symbols(name);
CREATE INDEX IF NOT EXISTS idx_symbols_kind ON symbols(kind);
CREATE INDEX IF NOT EXISTS idx_symbols_name_kind ON symbols(name, kind);
CREATE INDEX IF NOT EXISTS idx_symbols_file ON symbols(file_path);

-- Reference indexes for graph traversal
CREATE INDEX IF NOT EXISTS idx_references_target ON symbol_references(target_symbol_id);
CREATE INDEX IF NOT EXISTS idx_references_source ON symbol_references(source_symbol_id);
CREATE INDEX IF NOT EXISTS idx_references_kind ON symbol_references(kind);
CREATE INDEX IF NOT EXISTS idx_references_file ON symbol_references(file_path);

-- Chunk indexes for text search
CREATE INDEX IF NOT EXISTS idx_chunks_file ON chunks(file_path);
CREATE INDEX IF NOT EXISTS idx_chunks_lines ON chunks(file_path, start_line, end_line);

-- History indexes for timeline queries
CREATE INDEX IF NOT EXISTS idx_history_file ON history(file_path);
CREATE INDEX IF NOT EXISTS idx_history_timestamp ON history(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_history_file_time ON history(file_path, timestamp DESC);

-- Memory indexes for fast retrieval
CREATE INDEX IF NOT EXISTS idx_memory_category ON memory_kv(category);
CREATE INDEX IF NOT EXISTS idx_decision_date ON decision_log(date DESC);
CREATE INDEX IF NOT EXISTS idx_decision_status ON decision_log(status);

CREATE TABLE IF NOT EXISTS file_coverage (
    file_path TEXT PRIMARY KEY,
    percent REAL,
    uncovered_ranges TEXT,
    updated_at INTEGER,
    FOREIGN KEY(file_path) REFERENCES files(path) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS memory_kv (
    key TEXT PRIMARY KEY,
    value TEXT,
    category TEXT,
    updated_at INTEGER
);

CREATE TABLE IF NOT EXISTS decision_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT,
    status TEXT,
    date INTEGER,
    context TEXT,
    decision TEXT,
    consequences TEXT
);

CREATE TABLE IF NOT EXISTS memory_sessions (
    id TEXT PRIMARY KEY,
    project_path TEXT NOT NULL,
    session_name TEXT,
    started_at INTEGER DEFAULT (strftime('%s', 'now')),
    ended_at INTEGER
);

CREATE TABLE IF NOT EXISTS memory_observations (
    id TEXT PRIMARY KEY,
    session_id TEXT,
    type TEXT NOT NULL,
    tags TEXT,
    title TEXT NOT NULL,
    narrative TEXT,
    raw_data TEXT,
    embedding BLOB,
    token_count INTEGER,
    created_at INTEGER DEFAULT (strftime('%s', 'now')),
    FOREIGN KEY(session_id) REFERENCES memory_sessions(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_obs_session ON memory_observations(session_id);
CREATE INDEX IF NOT EXISTS idx_obs_type ON memory_observations(type);
`
