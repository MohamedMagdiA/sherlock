# Sentinel's Journal

## 2025-05-15 - [Unsanitized URL Construction]
**Vulnerability:** Usernames were directly injected into URL templates using `fmt.Sprintf` in `checker.go`. This allowed malicious usernames containing special characters (like `?`, `/`, or space) to alter the URL structure, potentially leading to query parameter injection or path manipulation.
**Learning:** Even simple string formatting for URLs can be dangerous if the input isn't sanitized. Go's `net/url` package provides `PathEscape` and `QueryEscape`, but blind application can be tricky when the template structure varies.
**Prevention:** Always use proper URL escaping functions when inserting user input into URLs. A helper function that detects the context (query vs path) based on the template structure can simplify this and ensure correctness.
