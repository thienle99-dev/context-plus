# Patch Implementation Details

## Logic

I implemented a `simpleApplyPatch` function in `internal/tools/code_edit_handlers.go` that parses Unified Diff hunks and applies them to the target file content.

## Features

- **Hunk Parsing**: Supports standard `@@ -O,L +N,L @@` headers.
- **Context Verification**: Checks if context lines and deleted lines match the original content. (Currently lax on whitespace for robustness).
- **Ordering**: Enforces hunk order and prevents overlaps.
- **Safety**: Errors out on mismatch or out-of-bounds access.

## Tools

- `apply_patch`: Writes the patched content to the file.
- `preview_patch`: Returns the patched content without writing.

## Limitations

- Does not support file renaming or mode changes.
- Does not fuzzily match context (requires exact match, though logic can be tuned).
- Strictly requires "Universal Newlines" (splits by `\n`).
