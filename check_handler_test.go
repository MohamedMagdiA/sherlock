package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func Test_statusChecker(t *testing.T) {
	type args struct {
		statusCode int
	}
	tests := []struct {
		name      string
		args      args
		wantFound bool
	}{
		{
			name: "Should be found when status code is 200",
			args: args{
				statusCode: 200,
			},
			wantFound: true,
		},
		{
			name: "Should not be found when status code is 404",
			args: args{
				statusCode: 404,
			},
			wantFound: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.args.statusCode)
			}))
			defer server.Close()

			checker := &Checker{
				results: make(chan *Check, 1),
				conf: &CheckConfig{
					ProxyURL: nil,
				},
				wg: &sync.WaitGroup{},
			}
			check := &Check{
				username: "test",
				site: &Site{
					profileURL: server.URL + "/%s",
				},
			}

			statusChecker(checker, check)

			result := <-checker.results
			if result.found != tt.wantFound {
				t.Errorf("statusChecker() found = %v, want %v", result.found, tt.wantFound)
			}
		})
	}

	t.Run("Should fail when ProbeURL is invalid", func(t *testing.T) {
		checker := &Checker{
			results: make(chan *Check, 1),
			conf: &CheckConfig{
				ProxyURL: nil,
			},
			wg: &sync.WaitGroup{},
		}
		check := &Check{
			username: "test",
			site: &Site{
				profileURL: "http://invalid-url",
			},
		}

		statusChecker(checker, check)

		result := <-checker.results
		if !result.failed {
			t.Errorf("statusChecker() failed = %v, want %v", result.failed, true)
		}
	})
}

func Test_bodyChecker(t *testing.T) {
	type args struct {
		body       string
		searchText string
	}
	tests := []struct {
		name      string
		args      args
		wantFound bool
	}{
		{
			name: "Should be found when search text is not in body",
			args: args{
				body:       "<body></body>",
				searchText: "Not Found",
			},
			wantFound: true,
		},
		{
			name: "Should not be found when search text is in body",
			args: args{
				body:       "<body>Not Found</body>",
				searchText: "Not Found",
			},
			wantFound: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, tt.args.body)
			}))
			defer server.Close()

			checker := &Checker{
				results: make(chan *Check, 1),
				conf: &CheckConfig{
					ProxyURL: nil,
				},
				wg: &sync.WaitGroup{},
			}
			check := &Check{
				username: "test",
				site: &Site{
					profileURL: server.URL + "/%s",
				},
			}

			bodyChecker(tt.args.searchText)(checker, check)

			result := <-checker.results
			if result.found != tt.wantFound {
				t.Errorf("bodyChecker() found = %v, want %v", result.found, tt.wantFound)
			}
		})
	}

	t.Run("Should fail when ProbeURL is invalid", func(t *testing.T) {
		checker := &Checker{
			results: make(chan *Check, 1),
			conf: &CheckConfig{
				ProxyURL: nil,
			},
			wg: &sync.WaitGroup{},
		}
		check := &Check{
			username: "test",
			site: &Site{
				profileURL: "http://invalid-url",
			},
		}

		bodyChecker("Not Found")(checker, check)

		result := <-checker.results
		if !result.failed {
			t.Errorf("bodyChecker() failed = %v, want %v", result.failed, true)
		}
	})
}

func Test_redirectChecker(t *testing.T) {
	type args struct {
		redirectURL         string
		redirectURLTemplate string
	}
	tests := []struct {
		name      string
		args      args
		wantFound bool
	}{
		{
			name: "Should be found when redirect URL does not match",
			args: args{
				redirectURL:         "https://example.com/other",
				redirectURLTemplate: "https://example.com/error",
			},
			wantFound: true,
		},
		{
			name: "Should not be found when redirect URL matches",
			args: args{
				redirectURL:         "https://example.com/error",
				redirectURLTemplate: "https://example.com/error",
			},
			wantFound: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, tt.args.redirectURL, http.StatusFound)
			}))
			defer server.Close()

			checker := &Checker{
				results: make(chan *Check, 1),
				conf: &CheckConfig{
					ProxyURL: nil,
				},
				wg: &sync.WaitGroup{},
			}
			check := &Check{
				username: "test",
				site: &Site{
					profileURL: server.URL + "/%s",
				},
			}

			redirectChecker(tt.args.redirectURLTemplate)(checker, check)

			result := <-checker.results
			if result.found != tt.wantFound {
				t.Errorf("redirectChecker() found = %v, want %v", result.found, tt.wantFound)
			}
		})
	}

	t.Run("Should fail when ProbeURL is invalid", func(t *testing.T) {
		checker := &Checker{
			results: make(chan *Check, 1),
			conf: &CheckConfig{
				ProxyURL: nil,
			},
			wg: &sync.WaitGroup{},
		}
		check := &Check{
			username: "test",
			site: &Site{
				profileURL: "http://invalid-url",
			},
		}

		redirectChecker("https://example.com/error")(checker, check)

		result := <-checker.results
		if !result.failed {
			t.Errorf("redirectChecker() failed = %v, want %v", result.failed, true)
		}
	})
}
