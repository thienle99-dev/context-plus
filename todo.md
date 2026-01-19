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

- [ ] **Chuẩn hoá response format**
  - Định nghĩa một struct chung cho HTTP response (thành công & lỗi), trả JSON có trường `success`, `error`, `data`, `request_id`.
  - Thay `http.Error` rải rác bằng helper `writeJSONError` có logging đi kèm.
- [ ] **Tách nhỏ `server.go`**
  - Tách handler theo domain: `projects`, `files/symbols`, `metrics/graph/search`, `logs/stats`.
  - Đảm bảo routing rõ ràng, dễ tìm (ví dụ: `projects.go`, `metrics.go`, ...).
- [ ] **Đồng bộ HTTP `/api/tools` với MCP tools**
  - Tạo nguồn dữ liệu chung (hoặc auto-generate) để danh sách tools trong HTTP API không bị lệch so với `internal/tools`.
- [ ] **Quan sát & debug**
  - Thêm request logging (method, path, duration, status code, project_id).
  - Gắn `request_id` vào log & response để trace end-to-end.
- [ ] **Security cơ bản cho API**
  - Thiết kế cơ chế auth cho HTTP API (API key/JWT) thống nhất với mục tiêu trong `task.md`.
  - Cấu hình CORS chặt hơn, cho phép custom origin/headers qua config thay vì `*`.

---

## 2. MCP Tools Layer (`internal/tools`)

- [ ] **Chuẩn hoá pattern handler**
  - Viết helper chung cho việc:
    - Lấy `project` từ `project_id` (hiện có nhưng có thể mở rộng cho multi-project better UX).
    - Validate input (bắt buộc/optional fields) và trả error message chuẩn.
  - Đảm bảo tất cả `Handle*` dùng chung pattern (context, logging, error).
- [ ] **Context & cancellation**
  - Thread `context.Context` từ MCP server xuống các tầng `indexer`, `store`, `optimization` để có thể cancel long-running operations.
- [ ] **Grouping & discoverability**
  - Gom các tool definition theo domain (search, graph, dependency, security, memory, execution, context optimization, LSP) trong các file riêng thay vì một khối lớn khó nhìn.

---

## 3. Indexer & Watcher (`internal/indexer`, `internal/watcher`)

- [ ] **Backpressure & cấu hình worker**
  - Cho phép cấu hình số lượng worker & kích thước queue qua config/environment.
  - Thêm metric đơn giản (queue depth, processing rate) để nhận biết bottleneck.
- [ ] **Incremental indexing an toàn hơn**
  - Xem lại luồng `RefreshIndex` để:
    - Hạn chế race giữa watcher & manual refresh.
    - Có log rõ ràng khi file bị xóa, move, hoặc fail khi read.
- [ ] **Chiến lược indexing theo ưu tiên**
  - Ưu tiên file “nóng” (thay đổi gần đây, nhiều references, hoặc liên quan đến query gần nhất).
- [ ] **Unit test cho indexer pipeline**
  - Thêm test bao phủ:
    - File unchanged (skip re-index).
    - New file, deleted file, changed hash.
    - Embedder fail nhưng indexing vẫn tiếp tục.

---

## 4. Store & Database Layer (`internal/store`)

- [ ] **Abstraction & interface hoá**
  - Định nghĩa interface `Store`/`ReadStore`/`WriteStore` để:
    - Dễ mock trong test (không cần SQLite thật).
    - Dễ thay driver (hoặc backend khác) trong tương lai.
- [ ] **Tối ưu transaction & lỗi SQLite**
  - Rà soát lại tất cả chỗ dùng transaction (`ReplaceChunks`, symbol/ref ops) để:
    - Đảm bảo `defer Rollback` + `Commit` được kiểm tra lỗi.
    - Log rõ ràng khi conflict/busy.
- [ ] **Observability cho query nặng**
  - Thêm logging (hoặc metrics hook) cho các truy vấn “nặng”: search, similarity, dependency graph.
- [ ] **Schema migration strategy**
  - Thiết kế cơ chế versioning schema (migrations) khi mở rộng feature trong tương lai.

---

## 5. Context Optimization & Embeddings (`internal/optimization`, `internal/embeddings`)

- [ ] **Cấu hình Embedder linh hoạt**
  - Gom cấu hình OpenAI/khác vào một `config` rõ ràng (model, timeout, batch size, rate-limiting).
  - Cho phép chọn `noop` embedder vs. real embedder qua config/project-level setting.
- [ ] **Tokenization đa ngôn ngữ**
  - Mở rộng `Tokenizer` để support language khác ngoài Go (TS/JS/Python/Rust) hoặc cho phép chọn tokenizer theo file.
- [ ] **Chi tiết hoá output context**
  - Thêm metadata structured (thay vì chỉ plain text) để client dễ hiển thị:
    - Danh sách file + đoạn (line ranges) được include.
    - Điểm relevance và cấp độ compression.
- [ ] **Caching cho query lặp lại**
  - Cache kết quả `OptimizeForQuery`/`GetRelevantContext` cho query + project trong một khoảng thời gian ngắn để tránh truy vấn DB lặp lại.

---

## 6. LSP Integration (`internal/lsp`)

- [ ] **Quản lý lifecycle LSP client**
  - Đảm bảo khởi tạo/đóng LSP server clean, retry logic khi server chết.
  - Thống nhất config (đường dẫn `gopls`, `tsserver`, flags).
- [ ] **Timeout & fallback**
  - Thêm timeout rõ ràng cho call LSP; nếu LSP chậm hoặc fail, trả fallback hợp lý và log cảnh báo thay vì chặn request.
- [ ] **Test integration nhẹ**
  - Thêm test/integration nhỏ với fake LSP hoặc protocol-level mock để tránh regression cho các tool như `get_diagnostics`, `goto_definition_lsp`, `get_completions`.

---

## 7. Security & Hardening

- [ ] **API authentication & rate limiting**
  - Hoàn thiện các mục còn TODO trong `task.md` liên quan đến auth/rate limit và gắn chặt với HTTP server.
- [ ] **File system sandboxing**
  - Đảm bảo tất cả đường dẫn file được chuẩn hoá về bên trong `root_path`, tránh traversals (đã có `fs` nhưng cần audit & test).
- [ ] **Audit logging cho operation nhạy cảm**
  - Log các thao tác như `editFile`, `applyPatch`, `delete/move file`, `run_tests`, `run_linter` với project_id, user/máy gọi (nếu có), timestamp.

---

## 8. Testing, DX & Tooling

- [ ] **Test matrix tối thiểu**
  - Thiết lập bộ test chính: unit test cho `indexer`, `optimization`, `analysis`, `security`, `tools handlers`.
- [ ] **Fake workspace & sample projects**
  - Tạo một vài sample project nhỏ (Go, TS/JS, mixed) để dùng làm fixture cho test & demo.
- [ ] **CLI/Dashboard UX**
  - Cải thiện dashboard:
    - Live logs panel (đã có trong `task.md` nhưng cần chi tiết hoá UX).
    - Bộ filter/search cho logs, stats, graph.
    - Hiển thị rõ trạng thái index (progress, errors, last run).

---

## 9. Code Style & Consistency

- [ ] **Chuẩn hoá logging**
  - Thống nhất sử dụng một logger (hiện đang dùng `slog` + logger riêng) với format/cấu trúc đồng nhất.
- [ ] **Go style & naming**
  - Pass toàn bộ project qua `go vet`, `staticcheck` hoặc tương đương; fix các warning quan trọng.
- [ ] **Documentation trong code**
  - Thêm GoDoc cho các type/exported function quan trọng (`Indexer`, `ContextOptimizer`, `Store`, `Handler`, v.v.) để IDE & LSP tận dụng được tối đa.

