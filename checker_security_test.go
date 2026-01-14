package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestPathTraversalVulnerability(t *testing.T) {
	// Use ServeMux which automatically handles path cleaning/redirects
	mux := http.NewServeMux()

	// Handle /users/ (Note trailing slash) - matches /users/* in standard Go mux behavior
	// actually for Go 1.22+ it matches more strictly, but let's just handle /users/
	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		fmt.Println("Server received path:", path)

		if path == "/users/" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Index page"))
			return
		}

		// If we get here with /users/test/.., ServeMux might have already redirected or cleaned it?
		// Actually, ServeMux cleans the path and redirects to the canonical path if it differs.
		// So if client requests /users/test/.., ServeMux responds with 301 to /users/

		// But statusChecker follows redirects?
		// statusChecker uses http.Client.Do, which follows redirects by default.

		w.WriteHeader(http.StatusNotFound)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	site := Site{
		name:       "test-traversal",
		profileURL: server.URL + "/users/%s",
		checkerFn:  statusChecker,
	}

	maliciousUsername := "test/.."

	checker := newChecker(maliciousUsername, &[]Site{site}, &url.URL{}, true)
	go checker.Check()

	result := <-checker.Results()

	// If vulnerable:
	// 1. Client sends /users/test/..
	// 2. Server (ServeMux) sees /users/test/.., cleans it to /users/
	// 3. Since /users/ != /users/test/.., it sends 301 Moved Permanently to /users/
	// 4. Client follows redirect to /users/
	// 5. Server responds 200 OK for /users/
	// 6. statusChecker sees 200 OK -> Found = true

	// If fixed (username encoded):
	// 1. Client sends /users/test%2F..
	// 2. Server sees /users/test/.. (escaped).
	//    Wait, ServeMux path matching...
	//    If properly escaped, it's just a segment "test/..".
	//    It should NOT trigger traversal to /users/.
	//    It should hit the handler, but path will be /users/test/.. (as string)
	//    and fallback to 404 in my handler logic above?
	//    Actually, ServeMux logic is complex.

	if result.found {
		t.Errorf("Vulnerability confirmed: Username '%s' triggered path traversal and was reported as FOUND.", maliciousUsername)
	} else {
		t.Logf("Safe: Username '%s' was NOT found.", maliciousUsername)
	}
}
