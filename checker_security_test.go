package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestUsernameInjection ensures that usernames with special characters
// (like newlines) do not cause panics or invalid request errors.
func TestUsernameInjection(t *testing.T) {
	username := "testuser\n"

	// Mock server that always returns 200
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	site := Site{
		name:       "test",
		profileURL: server.URL + "/%s",
		checkerFn:  statusChecker,
	}

	checker := newChecker(username, &[]Site{site}, &url.URL{}, false)

	check := &Check{
		username: checker.username,
		site:     &checker.sites[0],
	}

	// This should not panic
	go func() {
		// Consume result to prevent blocking
		<-checker.results
	}()
	statusChecker(checker, check)

	if check.failed {
		t.Errorf("Check failed with error: %s", check.errorMsg)
	}
}

// TestPathTraversal ensures that usernames containing path traversal sequences
// are properly escaped and do not traverse up the directory structure.
func TestPathTraversal(t *testing.T) {
	// Server expects request at /user/testuser
	// We will try to access /secret by injecting "../secret"

	mux := http.NewServeMux()
	mux.HandleFunc("/user/", func(w http.ResponseWriter, r *http.Request) {
		// Check if the path contains "..", which would indicate failed sanitization
		// depending on how the server/mux handles it.
		// But strictly speaking, if we sent %2F, it is NOT a traversal.
		if strings.Contains(r.URL.Path, "..") {
			// This might happen if the server doesn't normalize, but the client sent literals.
			// But Go's http.ServeMux cleans paths?
			// If we request /user/..%2Fsecret, the path seen by handler is /user/..%2Fsecret
		}
		w.WriteHeader(http.StatusOK)
	})

	traversalSuccess := false
	mux.HandleFunc("/secret", func(w http.ResponseWriter, r *http.Request) {
		traversalSuccess = true
		w.WriteHeader(http.StatusOK)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	site := Site{
		name:       "test",
		profileURL: server.URL + "/user/%s",
		checkerFn:  statusChecker,
	}

	vulnUsername := "../secret"

	checker := newChecker(vulnUsername, &[]Site{site}, &url.URL{}, false)

	check := &Check{
		username: checker.username,
		site:     &checker.sites[0],
	}

	go func() {
		<-checker.results
	}()

	statusChecker(checker, check)

	if traversalSuccess {
		t.Errorf("Path traversal succeeded! Accessed /secret")
	}
}
