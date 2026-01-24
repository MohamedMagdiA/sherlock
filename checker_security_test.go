package main

import (
	"testing"
)

func TestProfileURL_Escaping(t *testing.T) {
	// Case 1: Path Traversal prevention
	site := &Site{
		profileURL: "https://example.com/%s",
	}
	check := &Check{
		site:     site,
		username: "user/../admin",
	}

	url := check.ProfileURL()
	// path escaping: / -> %2F
	expected := "https://example.com/user%2F..%2Fadmin"
	if url != expected {
		t.Errorf("Path escaping failed. Expected: %s, Got: %s", expected, url)
	}

	// Case 2: Query Injection prevention
	site2 := &Site{
		profileURL: "https://example.com/user?id=%s",
	}
	check2 := &Check{
		site:     site2,
		username: "123&role=admin",
	}
	url2 := check2.ProfileURL()
	// query escaping: & -> %26, = -> %3D
	expected2 := "https://example.com/user?id=123%26role%3Dadmin"
	if url2 != expected2 {
		t.Errorf("Query escaping failed. Expected: %s, Got: %s", expected2, url2)
	}
}
