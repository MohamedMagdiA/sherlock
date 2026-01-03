## 2025-05-23 - Missing HTTP Client Timeout
**Vulnerability:** The `http.Client` created in `Checker.CreateClient` does not have a timeout configured.
**Learning:** Default `http.Client` has no timeout, meaning requests can hang indefinitely, potentially leading to resource exhaustion (goroutine leaks) if the target server is unresponsive.
**Prevention:** Always configure `Timeout` when creating `http.Client`. A reasonable timeout (e.g., 5-10 seconds) prevents indefinitely hanging requests.
