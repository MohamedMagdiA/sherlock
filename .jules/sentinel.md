## 2024-05-23 - URL Injection via Unsanitized Username
**Vulnerability:** Usernames were injected directly into URL templates using `fmt.Sprintf`, allowing path traversal (e.g. `user/../`) and potentially parameter injection.
**Learning:** Even in client-side tools, input validation/sanitization is crucial when constructing requests.
**Prevention:** Always use `url.PathEscape` or `url.QueryEscape` when injecting dynamic values into URL strings.
