## 2024-05-22 - [URL Injection via Unsanitized User Input]
**Vulnerability:** `fmt.Sprintf` was used to inject usernames directly into URL templates, allowing query parameter injection and potentially path traversal.
**Learning:** `fmt.Sprintf` is unaware of URL context. Path segments require `url.PathEscape` (which handles `/`), while query parameters require `url.QueryEscape` (which handles `&` and spaces differently). A context-aware helper is necessary when the template structure is variable.
**Prevention:** Use `escapeUsername` (or context-aware encoding) before formatting URLs. Never concatenate or format raw user input into URLs.
