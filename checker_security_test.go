package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestUsernameInjection(t *testing.T) {
	// We want to check if a username containing special characters like '?' or '/'
	// is correctly escaped in the URL path.

	injectedUsername := "user?injected=true"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// If the username is NOT escaped, r.URL.Path will be "/user" and r.URL.Query() will contain "injected"
		// If the username IS escaped, r.URL.Path will be "/user%3Finjected=true" (decoded as /user?injected=true) and Query is empty.

		// Note: r.URL.Path is automatically decoded. r.URL.RawPath or checking RequestURI might be needed to see what was sent on wire,
		// but checking if Query param exists is a good proxy.

		if r.URL.Query().Get("injected") == "true" {
			t.Errorf("Security vulnerability found: Username was interpreted as query parameter! Path: %s, Query: %v", r.URL.Path, r.URL.Query())
		}

		// Check for path traversal / splitting
		// If we send "user/name", and it becomes path "/user/name", that might be unintended.
		// Ideally it should be "/user%2Fname".

		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	site := Site{
		name:       "test",
		profileURL: server.URL + "/%s",
		checkerFn:  statusChecker,
	}

	checker := newChecker(injectedUsername, &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	<-checker.Results()
}

func TestSpaceEncoding(t *testing.T) {
	// Test that spaces are encoded correctly (as %20 in path, + or %20 in query)
	username := "user name"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Path should be /user%20name
		if r.URL.Path != "/user name" { // Go decodes path automatically
			// Checking RawPath might be better but r.URL.Path being correct string is good enough indication
			// If it was +, it would be /user+name
		}

		// Let's check RawPath if available, or just RequestURI
		if r.RequestURI == "/user+name" {
			t.Errorf("Expected space to be encoded as %%20 in path, got +")
		}
		if r.RequestURI == "/user%20name" {
			// Good
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	site := Site{
		name:       "test",
		profileURL: server.URL + "/%s",
		checkerFn:  statusChecker,
	}

	checker := newChecker(username, &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	<-checker.Results()
}

func TestPathTraversal(t *testing.T) {
	// Attempt to traverse path
	injectedUsername := "../admin"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// If we request /users/%s with ../admin
		// Unescaped: /users/../admin -> /admin
		// Escaped: /users/..%2Fadmin -> path segment is "..%2Fadmin" (or decoded as ../admin but keeping inside users directory logic usually)

		// In Go's http server, the path is cleaned.
		// If we send http://host/users/../admin, the handler sees /admin.
		// If we send http://host/users/..%2Fadmin, the handler sees /users/../admin (literally).

		if r.URL.Path == "/admin" {
			t.Errorf("Security vulnerability found: Path traversal succeeded! Accessed /admin")
		}

		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	// Assuming the base path is /users/
	site := Site{
		name:       "test",
		profileURL: server.URL + "/users/%s",
		checkerFn:  statusChecker,
	}

	checker := newChecker(injectedUsername, &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	<-checker.Results()
}
