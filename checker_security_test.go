package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestUsernameInjection(t *testing.T) {
	username := "user/name"
	// Expected: /user%2Fname (because path should be escaped)
	// Note: httptest server sees decoded Path in r.URL.Path, but RawPath/EscapedPath should show the truth.
	// r.URL.Path decodes %2F to /.
	// However, if we send "user/name" raw, r.URL.Path is "/user/name".
	// If we send "user%2Fname", r.URL.Path is "/user/name" (usually), but r.RequestURI should show encoded.

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify raw request URI to ensure it was sent encoded
		if !strings.Contains(r.RequestURI, "user%2Fname") {
			t.Errorf("Path Traversal Risk: Username was not escaped in URI. Got: %s", r.RequestURI)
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

func TestQueryInjection(t *testing.T) {
	username := "user?admin=1"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check for query injection.
		// If escaped correctly, '?' should be '%3F' and '=' should be '%3D' in the path.
		// And RawQuery should be empty (or at least not contain admin=1 injected from username).

		if r.URL.RawQuery != "" {
			t.Errorf("Security Risk: Query injection detected! RawQuery: %s", r.URL.RawQuery)
		}

		// PathEscape does not escape '=', which is allowed in path segments.
		// So we expect user%3Fadmin=1 (where ? is escaped).
		if !strings.Contains(r.RequestURI, "user%3Fadmin%3D1") && !strings.Contains(r.RequestURI, "user%3Fadmin=1") {
			t.Errorf("Input not escaped properly. URI: %s", r.RequestURI)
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

func TestQueryParamEscaping(t *testing.T) {
	// Test case where the username IS in the query parameter
	username := "user name"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Here we expect Space to be encoded as + or %20.
		// And it should be in the query.
		if !strings.Contains(r.URL.RawQuery, "q=user+name") && !strings.Contains(r.URL.RawQuery, "q=user%20name") {
			t.Errorf("Username in query param not properly escaped. RawQuery: %s", r.URL.RawQuery)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	site := Site{
		name:       "testquery",
		profileURL: server.URL + "/search?q=%s",
		checkerFn:  statusChecker,
	}

	checker := newChecker(username, &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	<-checker.Results()
}
