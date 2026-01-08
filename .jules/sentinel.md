## 2024-05-23 - URL Injection via Username
**Vulnerability:** Usernames were directly injected into URL strings using `fmt.Sprintf` without sanitization. This allowed characters like `/`, `?`, and `&` to alter the URL structure or inject query parameters.
**Learning:** Simple string replacement is insufficient for constructing URLs with untrusted input. `url.PathEscape` (or `QueryEscape`) is necessary even for simple substitutions.
**Prevention:** Always use `url.PathEscape` when injecting user input into a URL path, and `url.QueryEscape` for query parameters.
