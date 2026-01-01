## 2024-05-23 - URL Injection Vulnerability via Unsanitized User Input
**Vulnerability:** Usernames were directly injected into URL strings using `fmt.Sprintf` without escaping.
**Learning:** In Go, string formatting does not automatically escape URL components. User input must be explicitly sanitized using `net/url` functions like `PathEscape` or `QueryEscape` before being used in URL construction to prevent malformed URLs or injection of path segments/query parameters.
**Prevention:** Always use `url.PathEscape` (for path segments) or `url.QueryEscape` (for query parameters) when inserting user-controlled strings into URLs.
