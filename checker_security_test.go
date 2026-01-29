package main

import (
	"testing"
)

func TestUsernameEscaping(t *testing.T) {
	tests := []struct {
		name     string
		template string
		username string
		expected string
	}{
		{
			name:     "Path Injection",
			template: "https://example.com/user/%s",
			username: "foo/bar",
			expected: "https://example.com/user/foo%2Fbar",
		},
		{
			name:     "Query Injection",
			template: "https://example.com/search?q=%s",
			username: "foo&bar=baz",
			expected: "https://example.com/search?q=foo%26bar%3Dbaz",
		},
		{
			name:     "Space in Path",
			template: "https://example.com/user/%s",
			username: "foo bar",
			expected: "https://example.com/user/foo%20bar",
		},
		{
			name:     "Space in Query",
			template: "https://example.com/search?q=%s",
			username: "foo bar",
			expected: "https://example.com/search?q=foo+bar",
		},
		{
			name:     "Complex Injection",
			template: "https://example.com/%s/profile",
			username: "../admin",
			expected: "https://example.com/..%2Fadmin/profile",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			site := Site{
				profileURL: tt.template,
			}
			check := Check{
				site:     &site,
				username: tt.username,
			}

			if got := check.ProfileURL(); got != tt.expected {
				t.Errorf("ProfileURL() = %v, want %v", got, tt.expected)
			}
		})
	}
}
