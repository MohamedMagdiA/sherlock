## 2024-05-22 - Secure URL Construction
**Vulnerability:** Unsanitized username injection into URL templates via `fmt.Sprintf` allowed path traversal and query injection.
**Learning:** `fmt.Sprintf` with `%s` into a URL string is dangerous. Go's `net/url` package distinguishes between `PathEscape` (safe for paths, encodes `?`) and `QueryEscape` (safe for queries, encodes space as `+`).
**Prevention:** Use context-aware escaping. Detect if the injection point is in the path or query string and apply the appropriate encoding function.
