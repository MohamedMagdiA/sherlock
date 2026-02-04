## 2025-05-18 - Unhandled http.NewRequest Errors
**Vulnerability:** `http.NewRequest` returns a nil request object when it encounters an error (e.g., invalid URL format). Ignoring this error allows execution to proceed to `req.Header.Set()`, causing a nil pointer dereference panic and Denial of Service.
**Learning:** Do not assume `http.NewRequest` only fails on invalid HTTP methods. It validates the URL structure and will fail on control characters (like `\n`) or other invalid URL components.
**Prevention:** Always check `err` immediately after calling `http.NewRequest`. Treat a nil request object as a critical failure state.
