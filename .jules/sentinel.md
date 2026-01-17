# Sentinel's Journal

## 2024-05-22 - URL Injection and Panic in HTTP Client
**Vulnerability:** Inputting a username with spaces (e.g., "foo bar") caused a panic in `statusChecker` because `http.NewRequest` returned an error which was ignored, leading to a nil pointer dereference on `req.Header.Set`. Additionally, lack of URL encoding allowed potential path traversal or malformed URLs.
**Learning:** `fmt.Sprintf` is unsafe for constructing URLs with untrusted input. `http.NewRequest` error checks are critical for stability.
**Prevention:** Always use `url.PathEscape` (or `QueryEscape`) when injecting user input into URLs. Always check `err` returned by `http.NewRequest` before using the request object.
