package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestPathTraversalPrevention(t *testing.T) {
	// A username that attempts path traversal
	username := "../admin"

	site := Site{
		name:       "TestSite",
		profileURL: "http://example.com/user/%s",
	}

	check := &Check{
		username: username,
		site:     &site,
	}

	urlStr := check.ProfileURL()

	// We expect the username to be escaped.
	// "../admin" should become "..%2Fadmin"
	expectedSubstring := "..%2Fadmin"

	if !strings.Contains(urlStr, expectedSubstring) {
		t.Errorf("Security check failed: Username was not properly escaped in URL. Got: %s, Expected to contain: %s", urlStr, expectedSubstring)
	}

	// Explicitly check that / is not present in the username part (it might be present in the base URL)
	// Base URL ends with /, so we check what follows.
	parts := strings.Split(urlStr, "http://example.com/user/")
	if len(parts) != 2 {
		t.Errorf("Unexpected URL structure: %s", urlStr)
	} else {
		userPart := parts[1]
		if strings.Contains(userPart, "/") {
			t.Errorf("Security check failed: Username part contains unescaped forward slash: %s", userPart)
		}
	}
}

func TestUsernameSanitization(t *testing.T) {
	// Check various special characters
	username := "user/name?query=1#fragment"

	site := Site{
		name:       "TestSite",
		profileURL: "http://example.com/%s",
	}

	check := &Check{
		username: username,
		site:     &site,
	}

	urlStr := check.ProfileURL()

	// Expect encoding
	// / -> %2F
	// ? -> %3F
	// # -> %23
	// = -> %3D

	if strings.Contains(urlStr, "?") || strings.Contains(urlStr, "#") {
		t.Errorf("Security check failed: URL contains unescaped special characters. Got: %s", urlStr)
	}

	if !strings.Contains(urlStr, "%2F") || !strings.Contains(urlStr, "%3F") || !strings.Contains(urlStr, "%23") {
		t.Errorf("Security check failed: URL does not contain expected encoded sequences. Got: %s", urlStr)
	}
}

func TestPanicOnInvalidURL(t *testing.T) {
	// Construct a checker with a site that has an INVALID URL template (contains newline)
	// This will cause http.NewRequest to fail regardless of username escaping
	// This ensures that we handle http.NewRequest errors gracefully instead of panicking
	site := Site{
		name:       "TestSite",
		profileURL: "http://example.com/\n%s",
		checkerFn:  statusChecker,
	}
	sites := []Site{site}

	username := "validuser"

	checker := newChecker(username, &sites, &url.URL{}, false)

	// Run Check() in a goroutine so we can consume results
	go checker.Check()

	// Consume results to prevent deadlock
	for result := range checker.Results() {
		// Since http.NewRequest fails, we expect result.failed to be true
		if !result.failed {
			t.Error("Expected check to fail due to invalid URL in template, but it succeeded")
		}
		if result.errorMsg == "" {
			t.Error("Expected error message to be set")
		}
	}
}
