## 2024-05-23 - Input-based Crash in http.NewRequest
**Vulnerability:** The application panicked when receiving a username containing a newline character. This is because `http.NewRequest` calls `url.Parse`, which returns an error for invalid URLs (like those with control characters). The application ignored this error and proceeded to use the nil request object, causing a segmentation fault.
**Learning:** Functions that return `(*T, error)` must have their error checked before dereferencing `T`. In Go, `http.NewRequest` is a common source of this if inputs are not trusted.
**Prevention:** Always check errors returned by `http.NewRequest` and similar constructors. Sanitize user input before using it to construct URLs to prevent both crashes and injection attacks.
