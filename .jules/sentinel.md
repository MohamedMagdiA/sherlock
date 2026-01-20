## 2024-05-23 - [Path Traversal in URL Generation]
**Vulnerability:** Usernames were directly injected into URL templates using `fmt.Sprintf` without sanitization. This allowed path traversal (e.g., `../`) and query parameter injection.
**Learning:** `fmt.Sprintf` is dangerous for URL construction when inputs are untrusted. Go's `url.PathEscape` handles path segments, but not query parameters (where `&` is special).
**Prevention:** Use context-aware escaping. I implemented `escapeUsername` which checks if the injection point is in the query string (after `?`) to choose between `QueryEscape` and `PathEscape`.

## 2024-05-23 - [Nil Pointer Dereference in Error Handling]
**Vulnerability:** `http.NewRequest` error was ignored in `check_handler.go`, leading to `req.Header.Set` causing a panic on a nil pointer if the request creation failed (e.g., due to invalid URL chars).
**Learning:** Always check errors from `http.NewRequest` before using the request object.
**Prevention:** Added error checks immediately after `NewRequest`.
