package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSecurity_PanicOnInvalidURL(t *testing.T) {
	// This test used to trigger a panic. Now it should pass gracefully.
	// The username contains a newline, which is invalid in a URL unless escaped.

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	site := Site{
		name:       "test",
		profileURL: server.URL + "/%s",
		checkerFn:  statusChecker,
	}

	checker := newChecker("invalid\nuser", &[]Site{site}, &url.URL{}, false)

	go checker.Check()
	result := <-checker.Results()

	if result.failed {
		t.Errorf("Expected check to succeed (valid URL after escaping), but failed with error: %s", result.errorMsg)
	}
	if !result.found {
		t.Errorf("Expected user to be found")
	}
}

func TestSecurity_PathTraversal(t *testing.T) {
	// Test if username containing ".." is properly escaped.

	var capturedURI string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedURI = r.RequestURI
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	site := Site{
		name:       "test",
		profileURL: server.URL + "/base/%s",
		checkerFn:  statusChecker,
	}

	// We inject "../secret". If escaped, it should be "%2E%2E%2Fsecret" (or similar).
	// If unescaped, it would be "../secret" which might resolve to "/secret" or stay "/base/../secret".
	checker := newChecker("../secret", &[]Site{site}, &url.URL{}, false)
	go checker.Check()
	<-checker.Results()

	t.Logf("Captured URI: %s", capturedURI)

	if strings.Contains(capturedURI, "../") {
		t.Errorf("Security Risk: Path traversal detected! URI: %s", capturedURI)
	}
	// We expect ..%2Fsecret because PathEscape escapes / to %2F but keeps .. as ..
	if !strings.Contains(capturedURI, "..%2Fsecret") && !strings.Contains(capturedURI, "%2E%2E%2Fsecret") {
		t.Logf("URI might not be properly escaped: %s", capturedURI)
	}
}
