package main

import (
	"testing"
)

func TestProfileURLSanitization(t *testing.T) {
	tests := []struct {
		name       string
		profileURL string
		username   string
		expected   string
	}{
		{
			name:       "Space in path",
			profileURL: "http://example.com/%s",
			username:   "foo bar",
			expected:   "http://example.com/foo%20bar", // PathEscape uses %20
		},
		{
			name:       "Slash in path",
			profileURL: "http://example.com/%s",
			username:   "foo/bar",
			expected:   "http://example.com/foo%2Fbar", // PathEscape escapes slash
		},
		{
			name:       "Space in query",
			profileURL: "http://example.com/user?id=%s",
			username:   "foo bar",
			expected:   "http://example.com/user?id=foo+bar", // QueryEscape uses +
		},
		{
			name:       "Ampersand in query",
			profileURL: "http://example.com/user?id=%s",
			username:   "foo&bar",
			expected:   "http://example.com/user?id=foo%26bar", // Must be escaped
		},
		{
			name:       "Path traversal injection",
			profileURL: "http://example.com/user/%s/details",
			username:   "../admin",
			expected:   "http://example.com/user/..%2Fadmin/details", // Must escape dots/slashes
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			site := Site{
				name:       "test",
				profileURL: tt.profileURL,
			}
			check := &Check{
				site:     &site,
				username: tt.username,
			}
			got := check.ProfileURL()
			if got != tt.expected {
				t.Errorf("ProfileURL() = %v, want %v", got, tt.expected)
			}
		})
	}
}
