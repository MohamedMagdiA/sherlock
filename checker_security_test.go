package main

import (
	"net/url"
	"testing"
)

func TestProfileURLSanitization(t *testing.T) {
	site := Site{
		profileURL: "https://example.com/%s",
	}
	check := Check{
		site:     &site,
		username: "user/name",
	}
	// Expected: https://example.com/user%2Fname
	expected := "https://example.com/user%2Fname"
	actual := check.ProfileURL()
	if actual != expected {
		t.Errorf("ProfileURL not sanitized: expected %s, got %s", expected, actual)
	}
}

func TestProbeURLSanitization(t *testing.T) {
	site := Site{
		profileURL: "https://example.com/%s",
	}
	check := Check{
		site:     &site,
		username: "user/name",
	}
	expected := "https://example.com/user%2Fname"
	actual := check.ProbeURL()
	if actual != expected {
		t.Errorf("ProbeURL not sanitized: expected %s, got %s", expected, actual)
	}

	siteWithProbe := Site{
		profileURL: "https://example.com/%s",
		probeURL:   "https://api.example.com/%s",
	}
	checkWithProbe := Check{
		site:     &siteWithProbe,
		username: "user/name",
	}
	expectedProbe := "https://api.example.com/user%2Fname"
	actualProbe := checkWithProbe.ProbeURL()
	if actualProbe != expectedProbe {
		t.Errorf("ProbeURL (probe) not sanitized: expected %s, got %s", expectedProbe, actualProbe)
	}
}

func TestClientTimeout(t *testing.T) {
	checker := newChecker("test", &[]Site{}, &url.URL{}, false)
	client := checker.CreateClient()
	if client.Timeout == 0 {
		t.Error("Client timeout not set")
	}
}
