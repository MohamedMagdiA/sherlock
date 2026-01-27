package main

import (
	"testing"
)

func TestUsernameSanitization(t *testing.T) {
	// Test 1: Path injection
	// The username contains '/' which should be escaped to '%2F' to avoid changing the path structure.
	username := "user/name"
	site := Site{profileURL: "https://example.com/%s"}
	check := &Check{username: username, site: &site}
	got := check.ProfileURL()
	want := "https://example.com/user%2Fname"
	if got != want {
		t.Errorf("Path sanitization failed: got %q, want %q", got, want)
	}

	// Test 2: Query injection
	// The username contains '&' and '=' which should be escaped to avoid injecting new query parameters.
	username = "foo&bar=baz"
	site = Site{profileURL: "https://example.com/?u=%s"}
	check = &Check{username: username, site: &site}
	got = check.ProfileURL()
	want = "https://example.com/?u=foo%26bar%3Dbaz"
	if got != want {
		t.Errorf("Query sanitization failed: got %q, want %q", got, want)
	}

	// Test 3: Mixed context (ProbeURL using QueryEscape when '?' is present)
	username = "test space"
	site = Site{
		profileURL: "https://example.com/%s",
		probeURL:   "https://example.com/api?user=%s",
	}
	check = &Check{username: username, site: &site}

	// ProbeURL uses probeURL field
	gotProbe := check.ProbeURL()
	// QueryEscape turns space into '+'
	wantProbe := "https://example.com/api?user=test+space"
	if gotProbe != wantProbe {
		t.Errorf("ProbeURL sanitization failed: got %q, want %q", gotProbe, wantProbe)
	}

	// ProfileURL uses profileURL field (no query)
	gotProfile := check.ProfileURL()
	// PathEscape turns space into '%20'
	wantProfile := "https://example.com/test%20space"
	if gotProfile != wantProfile {
		t.Errorf("ProfileURL sanitization failed: got %q, want %q", gotProfile, wantProfile)
	}
}
