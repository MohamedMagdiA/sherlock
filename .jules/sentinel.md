## 2024-05-23 - [Critical] Nil Pointer Dereference in `http.NewRequest`
**Vulnerability:** The application was crashing when an invalid username (e.g., containing spaces or control characters) was provided. `http.NewRequest` returned an error and a nil request, but the code proceeded to access `req.Header`, causing a panic.
**Learning:** Always check for errors immediately after `http.NewRequest` before accessing the request object.
**Prevention:** Added error handling blocks in `statusChecker`, `bodyChecker`, and `redirectChecker`.

## 2024-05-23 - [Enhancement] Unbounded HTTP Client
**Vulnerability:** The default `http.Client` has no timeout, which could cause the application to hang indefinitely if a target server is unresponsive (DoS).
**Learning:** Go's default `http.Client` is not suitable for production use without configuration.
**Prevention:** Configured `http.Client` with a 10-second timeout.

## 2024-05-23 - [Enhancement] Username Injection in URLs
**Vulnerability:** Usernames were injected directly into URLs using `fmt.Sprintf`. While primarily an availability issue (invalid URLs), it could potentially lead to unexpected behavior.
**Learning:** Always URL-encode user input before injecting it into a URL path or query parameter.
**Prevention:** Used `url.QueryEscape` and replaced `+` with `%20` to sanitize usernames.
