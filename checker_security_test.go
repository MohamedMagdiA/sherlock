package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestUsernameInjection checks if the checker properly handles usernames with special characters
// that could lead to URL injection or path traversal.
func TestUsernameInjection(t *testing.T) {
	// 1. Path Traversal Test
	// Scenario: Profile URL is like "http://site.com/users/%s"
	// Malicious Username: "../admin"
	// Expected Behavior: The request should probably NOT go to "http://site.com/admin"
	// However, since we are just checking if it exists, maybe we just want to ensure it is properly encoded?
	// If we encode it, it becomes "http://site.com/users/..%2Fadmin", which is safe (it looks for a user named "../admin").

	t.Run("Path Traversal Injection", func(t *testing.T) {
		var capturedPath string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedPath = r.URL.Path
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		site := Site{
			name:       "test-path",
			profileURL: server.URL + "/users/%s",
			checkerFn:  statusChecker,
		}

		// Malicious username
		username := "../admin"

		checker := newChecker(username, &[]Site{site}, &url.URL{}, false)
		go checker.Check()
		<-checker.Results()

		// If simply formatted, path becomes /users/../admin -> /admin
		// We want it to be /users/..%2Fadmin or similar, keeping the username as a segment.

		// Note: net/http client cleans up the path before sending.
		// If we create a request with /users/../admin, it sends /admin.
		// So we must verify what hit the server.

		if capturedPath == "/admin" {
			t.Errorf("Security Vulnerability: Path traversal successful. Captured path: %s", capturedPath)
		} else {
			t.Logf("Path captured: %s", capturedPath)
		}
	})

	// 2. Query Parameter Injection
	// Scenario: Profile URL is like "http://site.com/profile?u=%s"
	// Malicious Username: "foo&admin=true"
	t.Run("Query Parameter Injection", func(t *testing.T) {
		var capturedQuery url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedQuery = r.URL.Query()
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		site := Site{
			name:       "test-query",
			profileURL: server.URL + "/profile?u=%s",
			checkerFn:  statusChecker,
		}

		username := "foo&admin=true"

		checker := newChecker(username, &[]Site{site}, &url.URL{}, false)
		go checker.Check()
		<-checker.Results()

		// If simply formatted, query becomes u=foo&admin=true.
		// We expect u to be "foo&admin=true" (encoded) or similar.

		uVal := capturedQuery.Get("u")
		adminVal := capturedQuery.Get("admin")

		if adminVal == "true" {
			t.Errorf("Security Vulnerability: Query injection successful. 'admin' param found.")
		}
		if uVal != username {
			// If it was split, uVal is "foo".
			// If it was encoded properly, uVal would receive the full string (depending on how server decodes).
			// But here the server sees it as separate params if not encoded.
			if uVal == "foo" {
				t.Errorf("Security Vulnerability: Username was split by injection.")
			}
		}
	})
}

// TestUnsafeChars checks for spaces and other unsafe URL characters
func TestUnsafeChars(t *testing.T) {
	t.Run("Space in username", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		site := Site{
			name:       "test-space",
			profileURL: server.URL + "/%s",
			checkerFn:  statusChecker,
		}

		username := "foo bar"

		checker := newChecker(username, &[]Site{site}, &url.URL{}, false)
		go checker.Check()
		result := <-checker.Results()

		if result.errorMsg != "" && strings.Contains(result.errorMsg, "invalid URL") {
			// This might be acceptable behavior (failing), but it shows lack of encoding.
			// Ideally it should encode to foo%20bar
			t.Logf("Request failed due to invalid URL: %s", result.errorMsg)
		} else {
             // If it didn't fail with "invalid URL", check if it actually made a request (captured server side?)
             // For now just observing.
		}
	})
}
