## 2025-05-15 - Unsanitized User Input in URL Construction & Panic
**Vulnerability:** User input was directly injected into URL strings via `fmt.Sprintf` without escaping. Additionally, `http.NewRequest` errors were ignored, leading to a nil pointer dereference panic if the URL was invalid (e.g. containing control characters).
**Learning:** `http.NewRequest` returns a nil request on error; failing to check the error leads to immediate crash (DoS). `url.PathEscape` is essential when constructing URLs dynamically from user input.
**Prevention:** Always check `err` from `http.NewRequest`. Always sanitize user input before injecting into URLs.
