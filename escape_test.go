package main

import (
	"testing"
)

func TestEscapeUsername(t *testing.T) {
	tests := []struct {
		name     string
		template string
		username string
		want     string
	}{
		{
			name:     "Path injection",
			template: "https://example.com/%s",
			username: "foo/bar",
			want:     "foo%2Fbar",
		},
		{
			name:     "Path traversal",
			template: "https://example.com/%s",
			username: "../admin",
			want:     "..%2Fadmin",
		},
		{
			name:     "Query injection",
			template: "https://example.com/search?q=%s",
			username: "foo&bar=1",
			want:     "foo%26bar%3D1",
		},
		{
			name:     "Mixed context (path)",
			template: "https://example.com/%s/details",
			username: "foo/bar",
			want:     "foo%2Fbar",
		},
		{
			name:     "Mixed context (query)",
			template: "https://example.com/details?user=%s&sort=asc",
			username: "foo&bar",
			want:     "foo%26bar",
		},
		{
			name:     "Space in path",
			template: "https://example.com/%s",
			username: "foo bar",
			want:     "foo%20bar", // PathEscape uses %20
		},
		{
			name:     "Space in query",
			template: "https://example.com/search?q=%s",
			username: "foo bar",
			want:     "foo+bar", // QueryEscape uses +
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeUsername(tt.template, tt.username)
			if got != tt.want {
				t.Errorf("escapeUsername(%q, %q) = %q, want %q", tt.template, tt.username, got, tt.want)
			}
		})
	}
}

func TestCheck_ProfileURL_Sanitization(t *testing.T) {
	site := Site{
		profileURL: "https://example.com/%s",
	}
	check := &Check{
		site:     &site,
		username: "foo/bar",
	}

	want := "https://example.com/foo%2Fbar"
	got := check.ProfileURL()

	if got != want {
		t.Errorf("ProfileURL() = %q, want %q", got, want)
	}
}
