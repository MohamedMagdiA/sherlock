## 2024-05-23 - Unsanitized User Input in URL Construction
**Vulnerability:** Usernames were being injected directly into URL templates using `fmt.Sprintf` without sanitization.
**Learning:** This could lead to malformed URLs or potentially HTTP Parameter Pollution if the username contained special characters like `?` or `&`. While Go's `http.Client` is generally safe against CRLF injection, constructing URLs unsafely is still a bad practice.
**Prevention:** Always use `url.PathEscape` (or `url.QueryEscape` depending on context) when injecting user input into URL paths or query parameters.

## 2024-05-23 - Missing HTTP Client Timeout
**Vulnerability:** The `http.Client` was initialized without a timeout, meaning requests could hang indefinitely.
**Learning:** Default Go HTTP clients do not have a timeout, which can lead to resource exhaustion (goroutine leaks) if the server is slow or unresponsive. This is a common DoS vector.
**Prevention:** Always ensure `http.Client` has a `Timeout` set, or use context with timeout for individual requests.
