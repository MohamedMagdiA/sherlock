package main

import (
	"net/url"
	"testing"
)

func TestSecurity_InputPanic(t *testing.T) {
	// This test uses a username with a newline character, which causes http.NewRequest to return an error
	// and a nil *http.Request. The current implementation ignores this error and attempts to access
	// fields of the nil request, causing a panic.

	// We defer a recovery to catch the panic. If it panics, we log it.
	// In a fixed version, this should NOT panic.
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
            // fail the test because we don't want panics
            t.Fail()
		}
	}()

	site := Site{
		name:       "test",
		profileURL: "https://example.com/%s",
		checkerFn:  statusChecker,
	}

	// Username with newline character
	checker := newChecker("user\nname", &[]Site{site}, &url.URL{}, false)

    go func() {
        for range checker.Results() {}
    }()

	checker.Check()
}
