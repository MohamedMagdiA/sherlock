## 2024-05-23 - URL Injection via Unsanitized User Input
**Vulnerability:** Usernames were directly injected into URL templates using `fmt.Sprintf` without encoding.
**Learning:** Even in CLI tools, URL construction must handle special characters to prevent malformed requests or unexpected behavior.
**Prevention:** Always use `url.PathEscape` (or `url.QueryEscape`) when inserting variable data into URLs.
