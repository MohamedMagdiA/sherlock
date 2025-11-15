package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestClientReusability(t *testing.T) {
	// Create a mock server that records the client used for each request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Create a checker with a mock site that points to our test server
	mockSite := Site{
		name:       "mock-site",
		profileURL: server.URL + "/%s",
		checkerFn:  statusChecker,
	}
	sites := []Site{mockSite, mockSite}

	proxyURL, _ := url.Parse("")
	checker := newChecker("testuser", &sites, proxyURL, false)

	go checker.Check()

	var clients []*http.Client
	for result := range checker.Results() {
		clients = append(clients, result.client)
	}

	if len(clients) != 2 {
		t.Fatalf("Expected 2 results, but got %d", len(clients))
	}

	if clients[0] != clients[1] {
		t.Errorf("Expected the same client, but got different ones")
	}
}
