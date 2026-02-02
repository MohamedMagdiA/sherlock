## 2024-05-22 - [Unsanitized URL Construction]
**Vulnerability:** Username injection in URL templates via `fmt.Sprintf`. Usernames containing `/`, `?`, or `&` could manipulate the path or query parameters of the target URL.
**Learning:** `fmt.Sprintf` is unsafe for URL construction with untrusted input. `net/url` package's `PathEscape` and `QueryEscape` must be used. Also learned that `url.PathEscape` does not escape `..` but escapes `/`, which prevents directory traversal but leaves `..` as a literal if not separated by unescaped `/`.
**Prevention:** Always use `url.PathEscape` or `url.QueryEscape` when injecting data into URLs. Use a helper function to distinguish between path and query context if the template is fixed.
