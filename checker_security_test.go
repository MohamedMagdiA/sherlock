package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// TestNewRequestPanic reproduces the panic caused by an invalid URL passed to http.NewRequest.
func TestNewRequestPanic(t *testing.T) {
	// Setup a mock server (though we probably won't reach it if it panics before)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	// A username with a newline character will likely cause url.Parse (inside http.NewRequest) to fail.
	invalidUsername := "user\nname"

	// Create a dummy site that uses the username in the URL
	site := Site{
		name:       "TestSite",
		profileURL: ts.URL + "/%s",
		checkerFn:  statusChecker,
	}

	checker := &Checker{
		username: invalidUsername,
		results:  make(resultChan, 1),
		conf: &CheckConfig{
			Verbose:  true,
			ProxyURL: &url.URL{}, // Initialize this to avoid nil dereference if CreateClient checks it improperly
		},
	}

	check := &Check{
		site:     &site,
		username: invalidUsername,
	}

	// This function calls statusChecker, which should NOT panic.
	// We wrap it in a recover block to verify the panic is gone (after we fix it).
	// For now, running this test without the fix should fail with a panic.
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("The code panicked: %v", r)
		}
	}()

	// We invoke the checker function directly as in checkSite
	// We need to avoid the waitgroup stuff for this simple test
	statusChecker(checker, check)
}
