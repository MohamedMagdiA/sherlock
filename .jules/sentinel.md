## 2025-05-22 - URL Injection via fmt.Sprintf
**Vulnerability:** Usernames were directly injected into URL templates using `fmt.Sprintf` without sanitization, allowing path traversal (`../`) and query parameter injection (`&key=value`).
**Learning:** In Go, `fmt.Sprintf` is unsafe for URL construction when untrusted input is involved. Standard `net/url` encoding functions must be used.
**Prevention:** Use the `escapeUsername` helper which contextually applies `url.PathEscape` or `url.QueryEscape` depending on the template structure.
