package main

import (
	"net/url"
	"testing"
)

func TestPanic(t *testing.T) {
	// This username should cause http.NewRequest to fail
	// because it contains a control character (newline) which is invalid in URL
	username := "test\nuser"

	site := Site{
		name:       "Test",
		profileURL: "http://example.com/%s",
		checkerFn:  statusChecker,
	}

	checker := newChecker(username, &[]Site{site}, &url.URL{}, true)

	// This should panic if not handled
	go checker.Check()

	for range checker.Results() {
	}
}
