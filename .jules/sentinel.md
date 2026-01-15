## 2024-05-23 - Path Traversal and Panic Vulnerabilities in URL Construction
**Vulnerability:** The application constructed URLs by injecting raw usernames into templates using `fmt.Sprintf` and then passing them to `http.NewRequest` without error checking.
**Learning:**
1. `fmt.Sprintf` is not safe for URL construction; it allows path traversal (`../`) and other injections.
2. `http.NewRequest` can fail (e.g., on control characters like newline) and returns a nil Request. Ignoring the error leads to a nil pointer dereference panic when accessing `req.Header`.
3. `http.Client` defaults to no timeout, which can cause the application to hang indefinitely.
**Prevention:**
1. Use `url.PathEscape` (or `url.QueryEscape` depending on context) when injecting user input into URL paths.
2. ALWAYS check errors from `http.NewRequest` before using the request object.
3. Explicitly configure `http.Client` with a timeout.
