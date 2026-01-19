## 2026-01-19 - Path Traversal in URL Construction
**Vulnerability:** Usernames were directly injected into URL templates using `fmt.Sprintf` without sanitization. This allowed path traversal (e.g., `../`) and injection of invalid characters (e.g., `\n`) which caused panics.
**Learning:** `fmt.Sprintf` is not safe for URL construction when user input is involved. Go's `http.NewRequest` does not automatically escape path components.
**Prevention:** Always use `url.PathEscape` (or `url.QueryEscape` for query params) when inserting user input into URLs. Validate and sanitize input at the boundary.
