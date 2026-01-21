## Context Plus – Refactor & Enhancement TODO

Tài liệu này tập trung vào **enhance & refactor** cho codebase hiện tại (khác với lộ trình feature trong `task.md`).

---

## Ưu tiên tổng quát

- [ ] **P0 – Stability & Observability**
  - Chuẩn hoá error handling, logging, và surface HTTP/MCP để dễ debug và giảm lỗi khó truy vết.
- [ ] **P1 – Developer Experience**
  - Dọn dẹp kiến trúc bên trong (`api`, `tools`, `indexer`, `store`, `optimization`) để dễ mở rộng và test.
- [ ] **P2 – Performance & Scalability**
  - Tối ưu hoá indexing, context optimization và store cho codebase lớn/đa project.

---

## 1. API HTTP & Dashboard (`internal/api`)

- [x] **Chuẩn hoá response format**
  - Định nghĩa một struct chung cho HTTP response (thành công & lỗi), trả JSON có trường `success`, `error`, `data`, `request_id`.
  - Thay `http.Error` rải rác bằng helper `writeJSONError` có logging đi kèm.
- [x] **Tách nhỏ `server.go`**
  - Tách handler theo domain: `projects`, `files/symbols`, `metrics/graph/search`, `logs/stats`.
  - Đảm bảo routing rõ ràng, dễ tìm (ví dụ: `projects.go`, `metrics.go`, ...).
- [x] **Đồng bộ HTTP `/api/tools` với MCP tools**
  - Tạo nguồn dữ liệu chung (hoặc auto-generate) để danh sách tools trong HTTP API không bị lệch so với `internal/tools`.
- [x] **Quan sát & debug**
  - Thêm request logging (method, path, duration, status code, project_id).
  - Gắn `request_id` vào log & response để trace end-to-end.
- [x] **Security cơ bản cho API**
  - Thiết kế cơ chế auth cho HTTP API (API key/JWT) thống nhất với mục tiêu trong `task.md`.
  - Cấu hình CORS chặt hơn, cho phép custom origin/headers qua config thay vì `*`.

---

## 2. MCP Tools Layer (`internal/tools`)

- [x] **Chuẩn hoá pattern handler**
  - Viết helper chung cho việc:
    - Lấy `project` từ `project_id` (hiện có nhưng có thể mở rộng cho multi-project better UX).
    - Validate input (bắt buộc/optional fields) và trả error message chuẩn.
  - Đảm bảo tất cả `Handle*` dùng chung pattern (context, logging, error).
- [x] **Context & cancellation**
  - Thread `context.Context` từ MCP server xuống các tầng `indexer`, `store`, `optimization` để có thể cancel long-running operations.
- [x] **Grouping & discoverability**
  - Gom các tool definition theo domain (search, graph, dependency, security, memory, execution, context optimization, LSP) trong các file riêng thay vì một khối lớn khó nhìn.

### 2.1. Missing Agent Efficiency Tools (P0 - Critical)

Các tools này giúp agent làm việc **nhanh hơn và hiệu quả hơn** bằng cách giảm số lần gọi tool và tăng parallelization:

- [x] **`batch_execute_tools`** - Batch Operations
  - Cho phép agent gọi nhiều tools cùng lúc với một request.
  - Input: `[{tool: "search_code", args: {...}}, {tool: "get_symbol_references", args: {...}}]`
  - Output: `[{tool, result, error}, ...]` với kết quả từng tool.
  - Lợi ích: Giảm latency từ N round-trips xuống 1, đặc biệt khi agent cần gather nhiều thông tin.

- [x] **`execute_workflow`** - Workflow Orchestration
  - Định nghĩa workflow template (JSON/YAML) với các bước và dependencies.
  - Ví dụ: `["init_index", "summarize_codebase", "get_architecture_map"]` với auto-retry và error handling.
  - Hỗ trợ conditional steps (`if`, `when`) và parallel execution.
  - Lợi ích: Agent không cần tự orchestrate nhiều bước, giảm token usage và errors.

- [x] **`suggest_next_tools`** - Smart Tool Suggestions
  - Dựa trên query/context hiện tại, suggest các tools phù hợp tiếp theo.
  - Input: `query`, `current_context`, `recent_tools`
  - Output: `[{tool, reason, confidence}, ...]` với ranking.
  - Lợi ích: Agent biết nên dùng tool nào tiếp theo thay vì phải "đoán mò".

- [x] **`get_tool_status`** - Progress Tracking
  - Track progress của long-running operations (indexing, large searches, batch operations).
  - Input: `operation_id` hoặc `project_id`
  - Output: `{status, progress_percent, current_step, estimated_time_remaining}`
  - Lợi ích: Agent biết khi nào operation hoàn thành, tránh polling không cần thiết.

- [x] **`cache_query_result` / `get_cached_result`** - Result Caching
  - Cache kết quả của các queries phổ biến (search, context optimization, metrics).
  - Input: `query_hash`, `cache_ttl` (time-to-live)
  - Output: Cached result nếu còn valid, hoặc `null` nếu expired.
  - Lợi ích: Tránh tính toán lại cho queries giống nhau trong cùng session.

- [x] **`multi_file_operation`** - Multi-file Operations
  - Thực hiện operation trên nhiều files cùng lúc (read, compress, get_symbols, get_diagnostics).
  - Input: `operation`, `file_paths[]`, `options`
  - Output: `{file_path: result, ...}` với error handling per-file.
  - Lợi ích: Giảm số lần gọi tool khi agent cần xử lý nhiều files.

- [x] **`plan_query_execution`** - Query Planning
  - Phân tích query phức tạp và suggest execution plan tối ưu.
  - Input: `query` (ví dụ: "Find all functions that call X and are not tested")
  - Output: `{steps: [{tool, args, estimated_tokens}, ...], total_estimated_tokens, parallelizable: bool}`
  - Lợi ích: Agent biết trước cost và có thể optimize execution plan.

- [x] **`chain_tool_results`** - Context Chaining
  - Chain kết quả từ tool này làm input cho tool khác tự động.
  - Input: `[{tool, args}, ...]` với `use_previous_result: true`
  - Output: Final result với intermediate results được pass qua.
  - Lợi ích: Giảm token usage khi agent cần chain nhiều tools (ví dụ: search → read → analyze).

- [x] **`parallel_search`** - Parallel Multi-query Search
  - Thực hiện nhiều searches cùng lúc (text + semantic + symbol) và merge results.
  - Input: `queries[]`, `modes[]` (keyword/semantic/symbol)
  - Output: Merged và ranked results từ tất cả queries.
  - Lợi ích: Agent không cần gọi nhiều lần `search_code` với các modes khác nhau.

- [x] **`auto_retry_with_fallback`** - Smart Retry Logic
  - Tự động retry failed operations với exponential backoff và fallback strategies.
  - Input: `tool`, `args`, `max_retries`, `fallback_tool` (optional)
  - Output: Result từ retry hoặc fallback.
  - Lợi ích: Giảm manual retry logic trong agent, tăng reliability.

- [x] **`get_project_health`** - Quick Health Check
  - Trả về health status của project (indexing status, errors, warnings, metrics summary).
  - Input: `project_id`
  - Output: `{index_status, error_count, last_index_time, metrics_summary}`
  - Lợi ích: Agent biết ngay project có sẵn sàng để query hay cần re-index.

- [x] **`smart_file_discovery`** - Intelligent File Discovery
  - Suggest files liên quan đến query mà không cần đọc hết codebase.
  - Input: `query`, `max_files`
  - Output: `[{file_path, relevance_score, reason}, ...]`
  - Lợi ích: Agent biết nên đọc files nào trước, giảm token usage.

- [x] **`estimate_operation_cost`** - Cost Estimation
  - Estimate token cost và execution time cho một operation trước khi chạy.
  - Input: `tool`, `args`, `project_id`
  - Output: `{estimated_tokens, estimated_time_ms, complexity_score}`
  - Lợi ích: Agent có thể quyết định có nên chạy operation hay không dựa trên cost.

---

## 3. Indexer & Watcher (`internal/indexer`, `internal/watcher`)

- [x] **Backpressure & cấu hình worker**
  - Cho phép cấu hình số lượng worker & kích thước queue qua config/environment.
  - Thêm metric đơn giản (queue depth, processing rate) để nhận biết bottleneck.
- [x] **Incremental indexing an toàn hơn**
  - Xem lại luồng `RefreshIndex` để:
    - Hạn chế race giữa watcher & manual refresh.
    - Có log rõ ràng khi file bị xóa, move, hoặc fail khi read.
- [x] **Chiến lược indexing theo ưu tiên**
  - Ưu tiên file “nóng” (thay đổi gần đây, nhiều references, hoặc liên quan đến query gần nhất).
- [x] **Unit test cho indexer pipeline**
  - Thêm test bao phủ:
    - File unchanged (skip re-index).
    - New file, deleted file, changed hash.
    - Embedder fail nhưng indexing vẫn tiếp tục.

---

## 4. Store & Database Layer (`internal/store`)

- [x] **Abstraction & interface hoá**
  - Định nghĩa interface `Store`/`ReadStore`/`WriteStore` để:
    - Dễ mock trong test (không cần SQLite thật).
    - Dễ thay driver (hoặc backend khác) trong tương lai.
- [x] **Tối ưu transaction & lỗi SQLite**
  - Rà soát lại tất cả chỗ dùng transaction (`ReplaceChunks`, symbol/ref ops) để:
    - Đảm bảo `defer Rollback` + `Commit` được kiểm tra lỗi.
    - Log rõ ràng khi conflict/busy.
- [x] **Observability cho query nặng**
  - Thêm logging (hoặc metrics hook) cho các truy vấn “nặng”: search, similarity, dependency graph.
- [x] **Schema migration strategy**
  - Thiết kế cơ chế versioning schema (migrations) khi mở rộng feature trong tương lai.

---

## 5. Context Optimization & Embeddings (`internal/optimization`, `internal/embeddings`)

- [x] **Cấu hình Embedder linh hoạt**
  - Gom cấu hình OpenAI/khác vào một `config` rõ ràng (model, timeout, batch size, rate-limiting).
  - Cho phép chọn `noop` embedder vs. real embedder qua config/project-level setting.
- [x] **Tokenization đa ngôn ngữ**
  - Mở rộng `Tokenizer` để support language khác ngoài Go (TS/JS/Python/Rust) hoặc cho phép chọn tokenizer theo file.
- [x] **Chi tiết hoá output context**
  - Thêm metadata structured (thay vì chỉ plain text) để client dễ hiển thị:
    - Danh sách file + đoạn (line ranges) được include.
    - Điểm relevance và cấp độ compression.
- [x] **Caching cho query lặp lại**
  - Cache kết quả `OptimizeForQuery`/`GetRelevantContext` cho query + project trong một khoảng thời gian ngắn để tránh truy vấn DB lặp lại.

---

## 6. LSP Integration (`internal/lsp`)

- [x] **Quản lý lifecycle LSP client**
  - Đảm bảo khởi tạo/đóng LSP server clean, retry logic khi server chết.
  - Thống nhất config (đường dẫn `gopls`, `tsserver`, flags).
- [x] **Timeout & fallback**
  - Thêm timeout rõ ràng cho call LSP; nếu LSP chậm hoặc fail, trả fallback hợp lý và log cảnh báo thay vì chặn request.
- [x] **Test integration nhẹ**
  - Thêm test/integration nhỏ với fake LSP hoặc protocol-level mock để tránh regression cho các tool như `get_diagnostics`, `goto_definition_lsp`, `get_completions`.

---

## 7. Security & Hardening

- [x] **API authentication & rate limiting**
  - Hoàn thiện các mục còn TODO trong `task.md` liên quan đến auth/rate limit và gắn chặt với HTTP server.
- [x] **File system sandboxing**
  - Đảm bảo tất cả đường dẫn file được chuẩn hoá về bên trong `root_path`, tránh traversals (đã có `fs` nhưng cần audit & test).
- [x] **Audit logging cho operation nhạy cảm**
  - Log các thao tác như `editFile`, `applyPatch`, `delete/move file`, `run_tests`, `run_linter` với project_id, user/máy gọi (nếu có), timestamp.

---

## 8. Testing, DX & Tooling

- [x] **Test matrix tối thiểu**
  - Thiết lập bộ test chính: unit test cho `indexer`, `optimization`, `analysis`, `security`, `tools handlers`.
- [x] **Fake workspace & sample projects**
  - Tạo một vài sample project nhỏ (Go, TS/JS, mixed) để dùng làm fixture cho test & demo.
- [x] **CLI/Dashboard UX**
  - Cải thiện dashboard:
    - Live logs panel (đã có trong `task.md` nhưng cần chi tiết hoá UX).
    - Bộ filter/search cho logs, stats, graph.
    - Hiển thị rõ trạng thái index (progress, errors, last run).

---

## 9. Code Style & Consistency

- [x] **Chuẩn hoá logging**
  - Thống nhất sử dụng một logger (hiện đang dùng `slog` + logger riêng) với format/cấu trúc đồng nhất.
- [x] **Go style & naming**
  - Pass toàn bộ project qua `go vet`, `staticcheck` hoặc tương đương; fix các warning quan trọng.
- [x] **Documentation trong code**
  - Thêm GoDoc cho các type/exported function quan trọng (`Indexer`, `ContextOptimizer`, `Store`, `Handler`, v.v.) để IDE & LSP tận dụng được tối đa.

---

## 10. Agent Analytics & E2E Flows

- [x] **Agent Metrics & Telemetry**
  - Thu thập metrics: số lần gọi mỗi tool, tỉ lệ lỗi, latency (p50/p90/p99), số lần retry, số lần vượt token limit.
  - Thiết kế schema và storage cho metrics (có thể tái sử dụng `store` hoặc file/log riêng).
  - Thêm tool `get_agent_metrics` để agent/UX có thể query nhanh.

- [x] **E2E Flows theo Client**
  - Định nghĩa các kịch bản chuẩn cho từng client:
    - Claude: debug bug, refactor hàm, security review.
    - Cursor: \"jump in\", quick-fix, guided refactor.
    - Antigravity/Codex: indexing + audit pipeline.
    - Copilot: pre-flight analysis trước khi generate code.
  - Tạo docs/workflow JSON mô tả rõ từng flow dùng những tools nào, theo thứ tự nào.

- [x] **Tool Ergonomics cho Agent**
  - Chuẩn hoá input/output cho các tools meta (`batch_execute_tools`, `execute_workflow`, `plan_query_execution`, `estimate_operation_cost`) để agent dễ parse và compose.
  - Viết \"Agent Cheatsheet\" (ngắn, thực dụng) giải thích:
    - Khi nào dùng `get_relevant_context` vs `optimize_context_for_query`.
    - Khi nào nên batch vs multi-file vs parallel search.

- [x] **Robustness & Fallbacks**
  - Đảm bảo các tools meta có error model thống nhất: `{code, message, hint}`.
  - Thêm fallback hợp lý khi embedder/LSP/git không khả dụng (reduced mode nhưng vẫn trả lời được).

- [x] **Auto-sync Rules & Docs**
  - Xây tool `generate_rules_from_tools`:
    - Đọc danh sách tools từ `internal/tools` → generate/update các file trong `rules/` và snippet `.cursorrules`.
  - Giảm nguy cơ lệch giữa code thực tế và hướng dẫn cho agent.

---

## 11. Production Hardening & Operational Readiness

- [x] **Config Profiles (dev/local/prod)**
  - Thiết kế cơ chế cấu hình profile (ENV/flag) phân biệt: log level, bật/tắt dashboard, bật/tắt security scan mặc định.
  - Đảm bảo khi chạy ở chế độ "prod" mọi đường đi nguy hiểm (public dashboard, debug endpoints) đều off by default.

- [x] **Graceful Shutdown**
  - Đảm bảo khi process bị dừng (SIGINT/SIGTERM) thì:
    - Đóng `Store` và DB connection an toàn.
    - Dừng indexer workers, watcher, LSP client, git integration một cách clean.
  - Thêm test/integration đơn giản (start → work → shutdown) để tránh leak handle/goroutine.

- [x] **Server Status & Health Tools**
  - Thêm tool `get_server_status` hoặc HTTP endpoint nhẹ:
    - Trả về: version, uptime, số project active, indexer queue length, trạng thái DB.
  - Dùng để nhanh chóng kiểm tra Context Plus "khỏe" hay không khi client gặp lỗi.

- [x] **Versioning & Changelog**
  - Gắn `version` (semver) vào:
    - Output của `get_server_status` và/hoặc `get_agent_metrics`.
    - README (badge version) và `CHANGELOG.md` cho các thay đổi lớn.
  - Đảm bảo mọi breaking change đều được ghi lại rõ trong changelog.

---

## 12. Refining Tools (Based on Review)

- [x] **Implement Missing Tools (Critical)**
  - `create_file`: Create new files (currently missing).
  - `copy_file`: Copy files (useful for backups/refactors).
  - `rename_symbol`: Direct LSP rename tool.
  - `find_file`: Fuzzy file finder (e.g., `user/auth.ts` -> `src/users/authentication.ts`).

- [x] **Fix `batch_execute_tools`**
  - Update `batch_handlers.go` to support ALL registered tools dynamically (or at least add missing ones vs `run_tests`, `run_linter`, `edit_file`, `goto_definition_lsp`).
  - Currently uses a hardcoded whitelist that is missing many tools.

- [x] **Consolidate Redundant Tools**
  - Merge or clarify `get_symbol_definition` (Graph) vs `goto_definition_lsp` (LSP).
    - Prefer LSP for precision, fallback to Graph.
  - Clarify `find_implementations` vs `get_type_hierarchy` (hierarchy supersedes).
  - Deprecated `parallel_search` (use `batch_execute_tools`).
  - Deprecated `search_memory` (use `search_advanced_memory`).

- [x] **Rename/Expand `multi_file_operation`**
  - Currently only supports `read` and `scan_security`.
  - Rename to `read_multiple_files` OR expand to support edits/deletes.
