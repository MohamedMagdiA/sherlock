package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestSecurity_PathTraversal(t *testing.T) {
	// Setup a server that has a sensitive endpoint /admin
	// and a user endpoint /u/
	mux := http.NewServeMux()
	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		t.Logf("Hit /admin")
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/u/", func(w http.ResponseWriter, r *http.Request) {
		t.Logf("Hit /u/")
		w.WriteHeader(http.StatusNotFound) // Simulate user not found
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	site := Site{
		name:       "PathTraversalTest",
		profileURL: server.URL + "/u/%s",
		checkerFn:  statusChecker,
	}

	// We use a username that attempts to traverse up to /admin
	// If the application does not encode the username, it will request /u/../admin -> /admin
	// And since /admin returns 200 OK, the checker will report "found".
	username := "../admin"

	checker := newChecker(username, &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	result := <-checker.Results()

	// If the username was properly encoded, it would request /u/%2E%2E%2Fadmin
	// which would hit the "/u/" prefix handler (or 404), and NOT the /admin handler.
	// So we expect found to be false (secure).

	if result.found {
		t.Errorf("SECURITY REGRESSION: Path traversal allowed accessing /admin. Username was not properly escaped.")
	} else {
		t.Logf("Path traversal blocked (secure). Request was properly escaped.")
	}
}

func TestSecurity_QueryInjection(t *testing.T) {
	// Setup a server that checks if "role" parameter is injected
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role := r.URL.Query().Get("role")
		if role == "admin" {
			t.Logf("VULNERABILITY: Role 'admin' injected via query parameter!")
			w.WriteHeader(http.StatusOK) // Injected successfully
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	site := Site{
		name:       "QueryInjectionTest",
		profileURL: server.URL + "/api?user=%s",
		checkerFn:  statusChecker,
	}

	// Username contains injection attack
	username := "test&role=admin"

	checker := newChecker(username, &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	result := <-checker.Results()

	// If properly escaped, the query param "role" will NOT be present (it will be part of "user" value).
	// So the handler returns 404. found=false.
	// If vulnerable, handler returns 200. found=true.

	if result.found {
		t.Errorf("SECURITY REGRESSION: Query parameter injection successful.")
	} else {
		t.Logf("Query parameter injection blocked (secure).")
	}
}
