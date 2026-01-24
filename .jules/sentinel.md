## 2025-05-18 - URL Injection Prevention in Checkers
**Vulnerability:** Usernames were directly injected into URL templates using fmt.Sprintf, allowing path traversal (e.g. `user/../admin`) and query injection.
**Learning:** URL templates vary (path vs query), requiring different escaping strategies. Standard `url.PathEscape` is safe for paths but breaks queries (doesn't escape `&`, `=`). `url.QueryEscape` is safe for queries but can be ambiguous in paths (space becomes `+`).
**Prevention:** Use a context-aware helper `escapeUsername` that inspects the template (checking for `?`) to select the correct escaping function (`PathEscape` vs `QueryEscape`).
