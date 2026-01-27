## 2024-05-22 - Unsanitized URL Injection via fmt.Sprintf
**Vulnerability:** Usernames were injected directly into URL templates using `fmt.Sprintf`, allowing for path traversal and query parameter injection.
**Learning:** In Go URL construction, `fmt.Sprintf` is unsafe for untrusted input. Context-aware escaping (`url.PathEscape` vs `url.QueryEscape`) is required.
**Prevention:** Use a helper function like `escapeUsername` that inspects the template context (path vs query) and applies the correct escaping function before interpolation. Also, always handle `http.NewRequest` errors to prevent nil pointer panics.
