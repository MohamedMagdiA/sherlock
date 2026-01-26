package main

import (
	"net/url"
	"testing"
)

func TestSecurity_NewRequestErrorHandling(t *testing.T) {
	// This test attempts to trigger the http.NewRequest error branch.
	// We use a malformed URL template to force an error.

	// ":" is an invalid URL.
	site := Site{
		name:       "test",
		profileURL: ":",
		checkerFn:  statusChecker,
	}

	// We need to catch the panic if it happens (it shouldn't anymore)
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("CRITICAL: Application panics when processing invalid URL! Error: %v", r)
		}
	}()

	checker := newChecker("testuser", &[]Site{site}, &url.URL{}, true)
	check := &Check{
		username: checker.username,
		site:     &checker.sites[0],
	}

	// This function call used to panic if NewRequest failed.
	// Now it should handle the error gracefully.
    // It runs in the same goroutine so we need to consume the result from the channel
    // to prevent deadlock if we were running strictly, but here we just call the function.
    // Wait, statusChecker writes to checker.results.
    // If we don't read from checker.results, it will block forever (deadlock)!
    // Because checker.results is an unbuffered channel (make(resultChan)).

    // So we must read from results in a goroutine or make the channel buffered.

    // Let's make it buffered for the test or run reader concurrently.
    go func() {
        <-checker.results
    }()

	site.checkerFn(checker, check)

    if !check.failed {
        t.Errorf("Expected check to fail due to invalid URL, but it didn't.")
    }
    if check.errorMsg == "" {
        t.Errorf("Expected error message to be set, but it was empty.")
    }
}

func TestSecurity_UrlInjection(t *testing.T) {
	// This test checks if the username is properly escaped.
	// If we pass "user/name", it should be encoded to "user%2Fname"
	// otherwise it changes the path structure.

	username := "user/name"
	expectedURL := "http://example.com/user%2Fname"

	// Mock site
	site := Site{
		name:       "test",
		profileURL: "http://example.com/%s",
		checkerFn:  nil, // Not needed for this test
	}

	c := &Check{
		username: username,
		site:     &site,
	}

	actualURL := c.ProbeURL()
	if actualURL != expectedURL {
		t.Errorf("URL Injection Vulnerability: Expected %s, got %s", expectedURL, actualURL)
	}
}

func TestSecurity_QueryInjection(t *testing.T) {
    // Test injection in query parameter
    username := "user/name"
    // For query, path escape is also fine usually, but let's check what our implementation does.
    // Our implementation uses QueryEscape if %s is after ?.

    expectedURL := "http://example.com/?q=user%2Fname"

    site := Site{
        name: "test query",
        profileURL: "http://example.com/?q=%s",
        checkerFn: nil,
    }

    c := &Check{
        username: username,
        site: &site,
    }

    actualURL := c.ProbeURL()
    if actualURL != expectedURL {
         t.Errorf("Query Injection: Expected %s, got %s", expectedURL, actualURL)
    }
}
