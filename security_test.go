package main

import (
	"testing"
)

func TestProfileURLEncoding(t *testing.T) {
	site := Site{
		name:       "test",
		profileURL: "https://example.com/%s",
	}

	check := &Check{
		site:     &site,
		username: "user name", // Contains space
	}

    // CURRENT BEHAVIOR (VULNERABLE/INCORRECT): Space is preserved
	expectedUnsafe := "https://example.com/user name"
    // DESIRED BEHAVIOR: Space is encoded
    expectedSafe := "https://example.com/user%20name"

	got := check.ProfileURL()
	if got == expectedSafe {
         // Safe
    } else if got == expectedUnsafe {
		t.Errorf("Confirmed unsafe behavior: %q", got)
    } else {
        t.Errorf("Unexpected behavior: got %q, expected %q", got, expectedSafe)
    }
}
