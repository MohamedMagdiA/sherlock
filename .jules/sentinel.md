## 2025-05-18 - Input-based Panic and URL Injection
**Vulnerability:** The application was vulnerable to a Denial of Service (DoS) attack via panic. Malformed usernames (e.g., those containing control characters like `\n`) caused `http.NewRequest` to return an error and a `nil` request object. The code failed to check for this error immediately and proceeded to dereference the `nil` request object (e.g., `req.Header.Set`), causing a crash. Additionally, usernames were injected directly into URLs without sanitization, leading to potential URL injection or malformed requests.
**Learning:** `http.NewRequest` failure handling is critical. Always check `err` before using the returned `*http.Request`. Go's `net/url` strictness on control characters is a useful validation layer but must be handled gracefully.
**Prevention:**
1. Always handle errors from `http.NewRequest` immediately.
2. Use `url.PathEscape` (or `QueryEscape` depending on context) when injecting untrusted input into URL strings.
