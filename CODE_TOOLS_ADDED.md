# Added Code Edit Tools

## New Use Case

The Context Plus server now supports detailed code editing capabilities, allowing LLM clients to perform granular file modifications.

## Added Tools

### Line-Based Edits

- `replace_lines_code`: Replace a range of lines.
- `delete_lines`: Remove a range of lines.
- `insert_lines_before`: Insert text before a line.
- `insert_lines_after`: Insert text after a line.
- `append_lines`: Add text to file end.
- `prepend_lines`: Add text to file start.

### Pattern-Based Edits

- `replace_line_matching_pattern`: Regex find & replace on lines.
- `delete_lines_matching_pattern`: Delete lines matching regex.

### Structure Edits

- `surround_lines_with_block`: Wrap lines (e.g., try/catch, if check, comments).

### Patching (Pending Implementation)

- `apply_patch`: Apply unified diffs (placeholder).
- `preview_patch`: Preview patch results (placeholder).

## Implementation Details

- Created `internal/tools/code_edit_handlers.go` with all definitions and handlers.
- Updated `internal/tools/handlers.go` to register these tools.
- Handlers safely resolve project paths and handle file I/O.
