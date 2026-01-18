package main

import (
	"strings"
	"testing"
)

func TestSecurity_PathTraversal(t *testing.T) {
	site := Site{
		name:       "VulnerableSite",
		profileURL: "https://example.com/%s",
		probeURL:   "https://example.com/api/%s",
	}

	tests := []struct {
		name     string
		username string
		// We expect the username to be escaped in the URL
		wantProfileSubstring string
		wantProbeSubstring   string
	}{
		{
			name:                 "Path Traversal Attempt",
			username:             "../admin",
			wantProfileSubstring: "..%2Fadmin",
			wantProbeSubstring:   "..%2Fadmin",
		},
		{
			name:                 "Path Injection Attempt",
			username:             "foo/bar",
			wantProfileSubstring: "foo%2Fbar",
			wantProbeSubstring:   "foo%2Fbar",
		},
		{
			name:                 "Query Injection Attempt",
			username:             "user?admin=true",
			wantProfileSubstring: "user%3Fadmin=true",
			wantProbeSubstring:   "user%3Fadmin=true",
		},
		{
			name:                 "Space Injection",
			username:             "user name",
			wantProfileSubstring: "user%20name",
			wantProbeSubstring:   "user%20name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check := &Check{
				site:     &site,
				username: tt.username,
			}

			profileURL := check.ProfileURL()
			probeURL := check.ProbeURL()

			if !strings.Contains(profileURL, tt.wantProfileSubstring) {
				t.Errorf("ProfileURL() = %v, want substring %v", profileURL, tt.wantProfileSubstring)
			}
			if !strings.Contains(probeURL, tt.wantProbeSubstring) {
				t.Errorf("ProbeURL() = %v, want substring %v", probeURL, tt.wantProbeSubstring)
			}
		})
	}
}
