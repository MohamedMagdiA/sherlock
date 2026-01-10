package main

import (
	"net/url"
	"testing"
)

func TestSecurityCrash(t *testing.T) {
	// This test attempts to crash the application using a malformed URL scheme
	// that causes http.NewRequest to fail (returning nil req) and subsequently
	// panic if req is accessed without checking for nil.

	username := "user"

	// Mock site with invalid URL scheme in profileURL
	site := Site{
		name:       "test",
		profileURL: "://badscheme/%s",
		checkerFn:  statusChecker,
	}

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("The code panicked with %v", r)
		}
	}()

	checker := newChecker(username, &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	// Wait for result
	result := <-checker.Results()

	if result.failed != true {
		t.Errorf("Expected check to fail due to malformed URL scheme, but it didn't.")
	}

	if result.errorMsg == "" {
		t.Errorf("Expected an error message, got empty string.")
	}
}

func TestSecuritySanitization(t *testing.T) {
	// This test checks if the username is properly sanitized in the URL.
	// We use a character that needs escaping, like a space or slash.

	username := "user/name"
	site := Site{
		name:       "test",
		profileURL: "https://example.com/%s",
	}

	check := Check{
		site:     &site,
		username: username,
	}

	// After fix, this should return "https://example.com/user%2Fname"
	expected := "https://example.com/user%2Fname"
	actual := check.ProfileURL()

	if actual != expected {
		t.Errorf("ProfileURL sanitization check: got %q, want %q", actual, expected)
	}
}
