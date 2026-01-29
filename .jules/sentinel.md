## 2024-10-24 - Unsanitized URL Injection
**Vulnerability:** Usernames were directly injected into URL templates using `fmt.Sprintf`, allowing for path traversal and query parameter injection.
**Learning:** `fmt.Sprintf` is not safe for constructing URLs from untrusted input. Context-aware escaping (Path vs Query) is necessary because different parts of a URL have different reserved characters.
**Prevention:** Use a helper function to detect context (path vs query) and apply the appropriate `net/url` escaping function (`PathEscape` or `QueryEscape`) before interpolation.
