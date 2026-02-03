package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestUsernameInjection(t *testing.T) {
	// Mock server to verify what path/query it receives
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Logf("Received request: %s %s", r.Method, r.URL.String())
		// If we receive a query param "injected", the injection worked
		if r.URL.Query().Get("injected") == "true" {
			t.Errorf("INJECTION SUCCESSFUL: found 'injected=true' query param. The username was not properly escaped.")
		}
	}))
	defer server.Close()

	// Define a site that points to our mock server
	site := Site{
		name:       "VulnerableSite",
		profileURL: server.URL + "/user/%s",
		checkerFn:  statusChecker,
	}

	// Malicious username
	username := "baduser?injected=true"

	checker := newChecker(username, &[]Site{site}, &url.URL{}, true)

	// We consume results in a separate goroutine to avoid deadlock
	go func() {
		for range checker.Results() {
		}
	}()

	checker.Check()
}

func TestSpaceInUsername(t *testing.T) {
	site := Site{
		name:       "SpaceSite",
		profileURL: "http://example.com/user/%s",
		checkerFn:  statusChecker,
	}

	username := "user with space"
	checker := newChecker(username, &[]Site{site}, &url.URL{}, true)

	go func() {
		for res := range checker.Results() {
			if res.errorMsg != "" {
				t.Logf("Got error as expected (maybe): %s", res.errorMsg)
			}
		}
	}()

	checker.Check()
}
