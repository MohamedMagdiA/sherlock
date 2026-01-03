package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestCreateClientTimeout(t *testing.T) {
	checker := newChecker("testuser", &[]Site{}, &url.URL{}, false)
	client := checker.CreateClient()

	if client.Timeout != 5*time.Second {
		t.Errorf("Expected client timeout to be 5s, but got %v", client.Timeout)
	}
}

func TestStatusChecker(t *testing.T) {
	// Test case for a found user (200 OK)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	site := Site{
		name:       "test",
		profileURL: server.URL + "/%s",
		checkerFn:  statusChecker,
	}

	checker := newChecker("testuser", &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	result := <-checker.Results()

	if !result.found {
		t.Errorf("Expected user to be found, but they were not.")
	}

	// Test case for a not found user (404 Not Found)
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	site.profileURL = server.URL + "/%s"
	checker = newChecker("testuser", &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	result = <-checker.Results()

	if result.found {
		t.Errorf("Expected user to not be found, but they were.")
	}
}

func TestRedirectChecker(t *testing.T) {
	// Test case where the user is found (no redirect to the error URL)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.com/someotherpage", http.StatusFound)
	}))
	defer server.Close()

	site := Site{
		name:       "test",
		profileURL: server.URL + "/%s",
		checkerFn:  redirectChecker("https://example.com/error"),
	}

	checker := newChecker("testuser", &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	result := <-checker.Results()

	if !result.found {
		t.Errorf("Expected user to be found, but they were not.")
	}

	// Test case where the user is not found (redirect to the error URL)
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.com/error", http.StatusFound)
	}))
	defer server.Close()

	site.profileURL = server.URL + "/%s"
	checker = newChecker("testuser", &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	result = <-checker.Results()

	if result.found {
		t.Errorf("Expected user to not be found, but they were.")
	}
}

func TestBodyChecker(t *testing.T) {
	searchText := "user not found"

	// Test case where the user is found (searchText is not in the body)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Welcome to the user's profile!"))
	}))
	defer server.Close()

	site := Site{
		name:       "test",
		profileURL: server.URL + "/%s",
		checkerFn:  bodyChecker(searchText),
	}

	checker := newChecker("testuser", &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	result := <-checker.Results()

	if !result.found {
		t.Errorf("Expected user to be found, but they were not.")
	}

	// Test case where the user is not found (searchText is in the body)
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(searchText))
	}))
	defer server.Close()

	site.profileURL = server.URL + "/%s"
	checker = newChecker("testuser", &[]Site{site}, &url.URL{}, false)
	go checker.Check()

	result = <-checker.Results()

	if result.found {
		t.Errorf("Expected user to not be found, but they were.")
	}
}
