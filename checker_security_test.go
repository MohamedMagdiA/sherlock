package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestChecker_Security_UsernameEncoding(t *testing.T) {
	// Test that usernames are URL encoded to prevent path traversal / injection
	site := Site{
		profileURL: "https://example.com/%s",
	}

	tests := []struct {
		name     string
		username string
		want     string
	}{
		{"Slash", "foo/bar", "foo%2Fbar"},
		{"Space", "foo bar", "foo%20bar"},
		{"QuestionMark", "foo?bar", "foo%3Fbar"},
		{"Hash", "foo#bar", "foo%23bar"},
		{"Dot", "foo.bar", "foo.bar"}, // Dots are allowed
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Check{
				site:     &site,
				username: tt.username,
			}
			got := c.ProbeURL()
			if !strings.Contains(got, tt.want) {
				t.Errorf("ProbeURL() = %v, want substring %v", got, tt.want)
			}
		})
	}
}

func TestChecker_Security_CrashPrevention(t *testing.T) {
	// Verify that the statusChecker (and others) do not panic on invalid URLs

	// Use a URL that is definitely invalid for NewRequest: "http://%gh"
	// We use "%%gh" because Sprintf will consume %% as %.
	badSite := Site{
		name:       "BadSite",
		profileURL: "http://%%gh",
		checkerFn:  statusChecker,
	}

	checker := &Checker{
		results: make(chan *Check, 1),
		conf: &CheckConfig{
			Verbose:  true,
			ProxyURL: &url.URL{}, // Must initialize to avoid panic in CreateClient
		},
	}

	check := &Check{
		site:     &badSite,
		username: "user",
	}

	finished := make(chan bool)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("statusChecker panicked: %v", r)
			}
			finished <- true
		}()
		statusChecker(checker, check)
	}()

	<-finished

	// Read result
	result := <-checker.results
	if !result.failed {
		t.Error("Expected check to be marked as failed for invalid URL")
	}
	if result.errorMsg == "" {
		t.Error("Expected error message to be populated for invalid URL")
	}
}
