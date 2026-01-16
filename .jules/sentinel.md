## 2024-05-22 - Path Traversal and Panic in URL Checking
**Vulnerability:** Usernames were injected directly into URL templates using `fmt.Sprintf`, allowing path traversal (e.g., `../admin`) and malformed URLs. Additionally, `http.NewRequest` errors were ignored, leading to a nil pointer dereference panic when setting headers on a nil request object.
**Learning:** `fmt.Sprintf` does not perform any URL encoding. `http.NewRequest` does not guarantee a non-nil request object if it returns an error.
**Prevention:** Always use `url.PathEscape` when injecting user input into URL paths. Always check `err` returned by `http.NewRequest` before accessing the request object.
