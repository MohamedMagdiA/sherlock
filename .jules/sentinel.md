## 2025-05-15 - URL Username Injection
**Vulnerability:** Usernames were injected into URL templates using `fmt.Sprintf` without sanitization, allowing path traversal and query injection.
**Learning:** `fmt.Sprintf` is unsafe for URL construction. Context-aware escaping (`url.PathEscape` vs `url.QueryEscape`) is required depending on whether the injection point is in the path or query string.
**Prevention:** Sanitize all user inputs before injecting them into URL templates. Use `net/url` package functions.
