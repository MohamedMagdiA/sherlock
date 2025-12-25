package main

import (
	"testing"
)

func TestUsernameSanitization(t *testing.T) {
	// A username with characters that should be escaped in a URL path
	rawUsername := "user/name"
	// What we expect if sanitization IS applied (correct behavior)
	expectedSanitized := "https://example.com/user%2Fname"

	site := Site{
		name:       "TestSite",
		profileURL: "https://example.com/%s",
	}

	// We construct a Check directly to test ProfileURL method
	check := &Check{
		site:     &site,
		username: rawUsername,
	}

	result := check.ProfileURL()

	// Verify that it is currently escaped
	if result != expectedSanitized {
		t.Errorf("Expected sanitized URL '%s', but got '%s'", expectedSanitized, result)
	} else {
		t.Logf("Confirmed: ProfileURL returned sanitized URL: %s", result)
	}

	// Also check ProbeURL
	resultProbe := check.ProbeURL()
	if resultProbe != expectedSanitized {
		t.Errorf("Expected sanitized ProbeURL '%s', but got '%s'", expectedSanitized, resultProbe)
	}
}
