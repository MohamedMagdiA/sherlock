## 2024-05-23 - URL Injection in Go
**Vulnerability:** User input was directly formatted into URL strings using `fmt.Sprintf` without sanitization. This allowed attackers (or accidental input) to inject query parameters or malformed paths using characters like `?` and `#`.
**Learning:** `fmt.Sprintf` is not safe for URL construction when user input is involved. Even if `http.NewRequest` parses the URL, it parses the *result* of the string formatting, meaning injections have already happened.
**Prevention:** Always use `url.PathEscape` (or `url.QueryEscape`) on user input before injecting it into a URL path, or better yet, use `url.URL` struct methods to construct URLs safely.
