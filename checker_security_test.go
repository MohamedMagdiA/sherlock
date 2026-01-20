package main

import (
	"strings"
	"testing"
)

func TestSecurity_PathTraversal(t *testing.T) {
	unsafeUsername := "foo/bar"

	// Case 1: Path segment
	sitePath := Site{
		name:       "PathSite",
		profileURL: "https://example.com/user/%s",
	}
	checkPath := &Check{
		site:     &sitePath,
		username: unsafeUsername,
	}

	url := checkPath.ProfileURL()
	// We expect foo/bar to be escaped to foo%2Fbar
	if strings.Contains(url, "foo/bar") {
		t.Errorf("Path traversal vulnerability detected! URL: %s", url)
	}
	if !strings.Contains(url, "foo%2Fbar") {
		t.Errorf("Username not properly path-escaped. URL: %s", url)
	}

	// Case 2: Query parameter
	siteQuery := Site{
		name:       "QuerySite",
		profileURL: "https://example.com/search?q=%s",
	}
	checkQuery := &Check{
		site:     &siteQuery,
		username: "foo&bar",
	}

	urlQuery := checkQuery.ProfileURL()
	// We expect foo&bar to be escaped to foo%26bar (or similar that prevents parameter injection)
	if strings.Contains(urlQuery, "q=foo&bar") {
		t.Errorf("Parameter injection vulnerability detected! URL: %s", urlQuery)
	}
}

func TestSecurity_ProbeURL(t *testing.T) {
	unsafeUsername := "foo/bar"
	site := Site{
		name:       "ProbeSite",
		profileURL: "https://example.com/%s",
		probeURL:   "https://api.example.com/users/%s/details",
	}
	check := &Check{
		site:     &site,
		username: unsafeUsername,
	}

	url := check.ProbeURL()
	if strings.Contains(url, "foo/bar") {
		t.Errorf("Path traversal in ProbeURL detected! URL: %s", url)
	}
}
