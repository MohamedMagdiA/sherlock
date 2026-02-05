## 2024-05-23 - [URL Injection via Unsanitized String Formatting]
**Vulnerability:** Usernames were injected directly into URL templates using `fmt.Sprintf` without escaping. This allowed path traversal (e.g., `../`) and query parameter injection (e.g., `&admin=1`).
**Learning:** Simple string formatting is insufficient for constructing URLs from user input, especially when the injection point varies between path and query parameters. Go's `net/url` functions like `PathEscape` and `QueryEscape` handle different characters differently (`/` vs `&`).
**Prevention:** Use a helper function (like `escapeUsername`) that contextualizes the escape method based on the URL structure (path vs query) before injection.
