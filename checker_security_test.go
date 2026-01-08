package main

import (
	"fmt"
	"net/url"
	"testing"
)

func TestUsernameSanitization(t *testing.T) {
	unsafeUsername := "user/name with spaces?"

	site := Site{
		name:       "test",
		profileURL: "https://example.com/%s",
		probeURL:   "https://example.com/api/%s",
	}

	check := &Check{
		site:     &site,
		username: unsafeUsername,
	}

	// We expect PathEscape behavior: space -> %20, / -> %2F, ? -> %3F
	// Note: We use PathEscape because these are constructed mostly as path segments.
	expectedPath := url.PathEscape(unsafeUsername)
	expectedProfileURL := fmt.Sprintf("https://example.com/%s", expectedPath)
	expectedProbeURL := fmt.Sprintf("https://example.com/api/%s", expectedPath)

	if check.ProfileURL() != expectedProfileURL {
		t.Errorf("ProfileURL() is not sanitizing username correctly.\nGot:      %s\nExpected: %s", check.ProfileURL(), expectedProfileURL)
	}

	if check.ProbeURL() != expectedProbeURL {
		t.Errorf("ProbeURL() is not sanitizing username correctly.\nGot:      %s\nExpected: %s", check.ProbeURL(), expectedProbeURL)
	}
}
