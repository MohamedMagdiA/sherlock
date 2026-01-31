package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestEscapeUsername(t *testing.T) {
	tests := []struct {
		name     string
		template string
		username string
		want     string
	}{
		{
			name:     "Path injection simple",
			template: "https://example.com/%s",
			username: "foo bar",
			want:     "foo%20bar",
		},
		{
			name:     "Path injection with slash",
			template: "https://example.com/%s",
			username: "foo/bar",
			want:     "foo%2Fbar",
		},
		{
			name:     "Path injection with question mark",
			template: "https://example.com/%s",
			username: "foo?bar",
			want:     "foo%3Fbar",
		},
		{
			name:     "Query injection simple",
			template: "https://example.com/?u=%s",
			username: "foo bar",
			want:     "foo+bar",
		},
		{
			name:     "Query injection with ampersand",
			template: "https://example.com/?u=%s",
			username: "foo&bar",
			want:     "foo%26bar",
		},
		{
			name:     "Mixed injection path before query",
			template: "https://example.com/%s?q=1",
			username: "foo bar",
			want:     "foo%20bar",
		},
		{
			name:     "Subdomain injection",
			template: "https://%s.example.com",
			username: "foo bar",
			want:     "foo%20bar",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeUsername(tt.template, tt.username)
			if got != tt.want {
				t.Errorf("escapeUsername(%q, %q) = %q, want %q", tt.template, tt.username, got, tt.want)
			}
		})
	}
}

func TestCheckerSecurity_URLConstruction(t *testing.T) {
	// We want to verify that the HTTP request made by the checker uses the escaped username.

	// Mock server that records the request URL
	var receivedURI string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedURI = r.RequestURI
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	// 1. Test Path Injection
	// We use a username that contains characters that would break the path structure if not escaped
	site := Site{
		name:       "SecurityTestPath",
		profileURL: server.URL + "/user/%s",
		checkerFn:  statusChecker,
	}

	username := "foo/bar?baz"
	// Expected: /user/foo%2Fbar%3Fbaz

	checker := newChecker(username, &[]Site{site}, &url.URL{}, false)
	go checker.Check()
	<-checker.Results()

	// Verify path
	expectedURI := "/user/foo%2Fbar%3Fbaz"
	if receivedURI != expectedURI {
		t.Errorf("Path injection test: Request URI mismatch. Got %s, want %s", receivedURI, expectedURI)
	}

	// 2. Test Query Injection
	// We use a username that contains characters that would break the query structure if not escaped
	site.profileURL = server.URL + "/api?user=%s"
	site.name = "SecurityTestQuery"

	username = "foo&bar"
	// Expected: /api?user=foo%26bar

	checker = newChecker(username, &[]Site{site}, &url.URL{}, false)
	go checker.Check()
	<-checker.Results()

	expectedURI = "/api?user=foo%26bar"
	if receivedURI != expectedURI {
		t.Errorf("Query injection test: Request URI mismatch. Got %s, want %s", receivedURI, expectedURI)
	}
}
