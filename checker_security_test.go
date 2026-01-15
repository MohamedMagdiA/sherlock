package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestPathTraversalVulnerability(t *testing.T) {
	site := &Site{
		profileURL: "http://example.com/user/%s",
	}
	check := &Check{
		site:     site,
		username: "../admin",
	}

	rawURL := check.ProfileURL()
    t.Logf("Raw URL: %s", rawURL)

    // Check raw URL for vulnerabilities.
    // If the username was sanitized with url.PathEscape, "../admin" becomes "..%2Fadmin".
    // The raw URL should be "http://example.com/user/..%2Fadmin".
    // Vulnerable raw URL would be "http://example.com/user/../admin".

    // We check if the raw URL contains "/../" which indicates a path traversal segment.
	if strings.Contains(rawURL, "/../") {
		t.Logf("VULNERABLE: Raw URL contains unescaped '/../': %s", rawURL)
        t.Fail()
	} else if strings.Contains(rawURL, "..%2Fadmin") {
		t.Logf("SAFE: Raw URL is properly escaped: %s", rawURL)
    } else {
        // Unexpected format?
        t.Logf("WARNING: Unexpected URL format: %s", rawURL)
    }

    // Double check with url.Parse to ensure we understand what happened.
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("Failed to parse URL: %v", err)
	}
    // EscapedPath should confirm encoding
    t.Logf("Escaped Path: %s", parsedURL.EscapedPath())
}

func TestNewRequestPanic(t *testing.T) {
	c := &Checker{
		conf: &CheckConfig{
			ProxyURL: &url.URL{},
		},
		results: make(chan *Check, 1),
	}

	check := &Check{
		site: &Site{
			profileURL: "http://example.com/%s",
		},
		username: "invalid\nusername", // NewRequest fails on newline
	}

	defer func() {
		if r := recover(); r != nil {
			t.Logf("PANIC DETECTED: %v", r)
            t.Fail()
		}
	}()

	statusChecker(c, check)
}
