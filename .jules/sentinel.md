## 2024-05-23 - [Input-Based Panics]
**Vulnerability:** User input (username) containing control characters caused `http.NewRequest` to return an error and a nil request object. The code did not check for this error and dereferenced the nil request, leading to a panic (DoS).
**Learning:** `http.NewRequest` is not guaranteed to return a valid request object. Input validation (like `url.PathEscape`) is crucial even for constructing GET requests.
**Prevention:** Always handle the error returned by `http.NewRequest` before using the request object. Sanitize all user inputs used in URL construction using `url.PathEscape` to prevent malformed URLs and injection risks.
