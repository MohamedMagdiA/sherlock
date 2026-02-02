package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestUsernameInjection(t *testing.T) {
	// 1. Test Path Traversal / Injection
	// Username: "evil/path"
	// Template: "http://server/%s"
	// Expected RequestURI: "/evil%2Fpath" (escaped)
	// Current behavior (vulnerable): "/evil/path"

	serverPath := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// We expect the path to contain the escaped username
		if !strings.Contains(r.RequestURI, "evil%2Fpath") {
			t.Errorf("Path injection failed. RequestURI: %s, Expected to contain: evil%%2Fpath", r.RequestURI)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer serverPath.Close()

	sitePath := Site{
		name:       "test-path",
		profileURL: serverPath.URL + "/%s",
		checkerFn:  statusChecker,
	}

	checkerPath := newChecker("evil/path", &[]Site{sitePath}, &url.URL{}, false)
	go checkerPath.Check()
	<-checkerPath.Results()

	// 2. Test Query Parameter Injection
	// Username: "evil&param=1"
	// Template: "http://server/api?user=%s"
	// Expected RequestURI: "...user=evil%26param%3D1"
	// Current behavior (vulnerable): "...user=evil&param=1"

	serverQuery := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.RequestURI, "evil%26param%3D1") {
			t.Errorf("Query injection failed. RequestURI: %s, Expected to contain: evil%%26param%%3D1", r.RequestURI)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer serverQuery.Close()

	siteQuery := Site{
		name:       "test-query",
		profileURL: serverQuery.URL + "/api?user=%s",
		checkerFn:  statusChecker,
	}

	checkerQuery := newChecker("evil&param=1", &[]Site{siteQuery}, &url.URL{}, false)
	go checkerQuery.Check()
	<-checkerQuery.Results()

	// 3. Test Path Traversal
	// Username: "../evil"
	// Template: "http://server/users/%s"
	// Expected: "/users/..%2Fevil" (Note: PathEscape escapes '/', making it a single segment, so '..' is not traversal)

	serverTraversal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.RequestURI, "..%2Fevil") {
			t.Errorf("Path traversal failed. RequestURI: %s, Expected to contain: ..%%2Fevil", r.RequestURI)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer serverTraversal.Close()

	siteTraversal := Site{
		name:       "test-traversal",
		profileURL: serverTraversal.URL + "/users/%s",
		checkerFn:  statusChecker,
	}

	checkerTraversal := newChecker("../evil", &[]Site{siteTraversal}, &url.URL{}, false)
	go checkerTraversal.Check()
	<-checkerTraversal.Results()
}
