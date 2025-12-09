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

CREATE INDEX IF NOT EXISTS idx_symbols_name ON symbols(name);
CREATE INDEX IF NOT EXISTS idx_symbols_kind ON symbols(kind);
CREATE INDEX IF NOT EXISTS idx_symbols_name_kind ON symbols(name, kind);
CREATE INDEX IF NOT EXISTS idx_references_target ON symbol_references(target_symbol_id);
CREATE INDEX IF NOT EXISTS idx_references_source ON symbol_references(source_symbol_id);
CREATE INDEX IF NOT EXISTS idx_references_kind ON symbol_references(kind);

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
`
