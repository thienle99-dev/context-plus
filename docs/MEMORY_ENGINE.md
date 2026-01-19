# 🧠 Antigravity-Mem: Advanced Shadow Memory Engine

**Antigravity-Mem** is an automated, agent-centric shadow memory system integrated into `context-plus`. It moves beyond simple key-value storage to provide a high-fidelity record of development activity, architectural decisions, and project evolution.

## 🚀 Overview

The system operates as a "Shadow Memory" by automatically watching git activity, summarizing changes using LLMs, and indexing them for semantic retrieval. This allows AI agents to have long-term context about _why_ certain changes were made, not just _what_ changed.

## 🛠 Core Components

### 1. The Eye (Ingestion)

- **Git Ingestor**: Monitors git history to extract granular diffs since the last indexed state.
- **Commit Tracker**: Specifically designed to handle incremental updates, ensuring no developer activity is missed.

### 2. The Brain (Processing)

- **LLM Summarization**: Uses GPT-4o-mini (or compatible models) to compress raw diffs into structured "Observations".
- **Observation Structure**:
  - `Type`: Categorization (bugfix, decision, architecture, refactor, feature).
  - `Narrative`: A human-readable summary of the intent behind the change.
  - `Tags`: Concept-based tags (e.g., `auth`, `ui`, `performance`).
- **Semantic Embeddings**: Generates vector representations of narratives for high-accuracy search.

### 3. The Library (Storage)

- **SQLite Store**: Uses `BLOB` fields for vector storage and `TEXT` for structured metadata.
- **Hybrid Search**: Combines keyword matching (LIKE) with vector similarity (Cosine Distance) to find relevant memories.
- **File System Sync**: Automatically maintains a root-level `PROJECT_HISTORY.md` file as a physical, human-readable timeline.

## 🧰 MCP Tools

Antigravity-Mem exposes several tools to AI agents through the Model Context Protocol:

| Tool Name                | Description                                                                      | Key Arguments                     |
| ------------------------ | -------------------------------------------------------------------------------- | --------------------------------- |
| `checkpoint_memory`      | **The Master Tool**. Triggers automated ingestion, processing, and history sync. | `project_id`, `limit`             |
| `search_advanced_memory` | Performs hybrid search across all agent observations.                            | `project_id`, `query`, `limit`    |
| `get_project_timeline`   | Retrieves the chronological sequence of observations for a session.              | `project_id`, `session_id`        |
| `store_memory`           | Manual key-value storage for specific facts.                                     | `project_id`, `key`, `value`      |
| `log_decision`           | Explicitly logs an Architectural Decision Record (ADR).                          | `project_id`, `title`, `decision` |

## 📦 Data Schema

The system extends the project's SQLite database with the following tables:

- `memory_sessions`: Periodic clusters of activity.
- `memory_observations`: The core unit of memory containing LLM insights and embeddings.
- `memory_kv`: Simple persistent facts.
- `decision_log`: Formal records of project choices.

## 📖 Best Practices for Agents

1.  **Checkpoint Frequently**: Call `checkpoint_memory` after completing significant tasks or before switching contexts to ensure the project history is up to date.
2.  **Semantic Retrieval**: Use `search_advanced_memory` when a task requires understanding previous reasoning or related historical bugfixes.
3.  **Human Visibility**: The `PROJECT_HISTORY.md` file serves as the definitive source of truth for the developer to review what the agent has "remembered".

---

_Note: Advanced memory features require a valid `OPENAI_API_KEY` environment variable._
