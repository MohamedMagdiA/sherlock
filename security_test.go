package main

import (
	"testing"
)

func TestSecurity_PathInjection(t *testing.T) {
	// Vulnerability: Unescaped characters in username can alter URL structure
	// e.g. "admin/delete" in "http://site.com/%s" becomes "http://site.com/admin/delete"

	username := "bad/user"
	site := Site{
		name:       "test",
		profileURL: "https://example.com/%s",
		checkerFn:  statusChecker,
	}

	check := &Check{
		site:     &site,
		username: username,
	}

	expected := "https://example.com/bad%2Fuser"
	actual := check.ProfileURL()

	if actual != expected {
		t.Errorf("Security check failed: URL not properly escaped.\nExpected: %s\nActual:   %s", expected, actual)
	}

	probeActual := check.ProbeURL()
	if probeActual != expected {
		t.Errorf("Security check failed (ProbeURL): URL not properly escaped.\nExpected: %s\nActual:   %s", expected, probeActual)
	}
}
