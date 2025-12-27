## 2024-05-23 - [URL Injection Prevention]
**Vulnerability:** User input (username) was directly injected into URL strings using `fmt.Sprintf` without sanitization.
**Learning:** This allowed malformed URLs or potential path manipulation (e.g. `user/name` changing the path structure).
**Prevention:** Always use `url.PathEscape()` when injecting untrusted data into URL path segments.
