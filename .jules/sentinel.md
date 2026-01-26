## 2026-01-26 - Unsanitized URL Injection via fmt.Sprintf
**Vulnerability:** Usernames were directly injected into URL templates using `fmt.Sprintf` without escaping. This allowed injection of path segments (`/`) and query parameters (`?`), potentially leading to SSRF or logic bypass. Additionally, `http.NewRequest` errors were ignored, leading to panics on invalid URLs.
**Learning:** `fmt.Sprintf` is unsafe for URL construction with untrusted input. `http.NewRequest` returns a nil request on error, which must be handled.
**Prevention:** Use `escapeUsername` helper which applies `url.PathEscape` or `url.QueryEscape` depending on context. Always check `http.NewRequest` errors.
