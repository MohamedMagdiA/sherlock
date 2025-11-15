package main

import (
	"net/url"
	"reflect"
	"sync"
	"testing"
)

func Test_newChecker(t *testing.T) {
	type args struct {
		username string
		sites    *[]Site
		proxyURL *url.URL
		verbose  bool
	}
	tests := []struct {
		name string
		args args
		want *Checker
	}{
		{
			name: "Should create a new checker",
			args: args{
				username: "test",
				sites:    &[]Site{},
				proxyURL: &url.URL{},
				verbose:  false,
			},
			want: &Checker{
				username: "test",
				sites:    []Site{},
				results:  make(resultChan),
				conf: &CheckConfig{
					Verbose:  false,
					ProxyURL: &url.URL{},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newChecker(tt.args.username, tt.args.sites, tt.args.proxyURL, tt.args.verbose)
			if got.username != tt.want.username {
				t.Errorf("newChecker().username = %v, want %v", got.username, tt.want.username)
			}
			if !reflect.DeepEqual(got.sites, tt.want.sites) {
				t.Errorf("newChecker().sites = %v, want %v", got.sites, tt.want.sites)
			}
			if !reflect.DeepEqual(got.conf, tt.want.conf) {
				t.Errorf("newChecker().conf = %v, want %v", got.conf, tt.want.conf)
			}
		})
	}
}

func TestChecker_checkSite(t *testing.T) {
	t.Run("Should return error for illegal username", func(t *testing.T) {
		checker := &Checker{
			results:  make(chan *Check, 1),
			wg:       &sync.WaitGroup{},
			username: "test!",
		}
		check := &Check{
			username: "test!",
			site: &Site{
				regexCheck: `^[a-zA-Z0-9]+$`,
			},
		}
		checker.wg.Add(1)
		go checker.checkSite(check)
		checker.wg.Wait()
		result := <-checker.results
		if result.errorMsg != "Illegal username format!" {
			t.Errorf("checkSite() errorMsg = %v, want %v", result.errorMsg, "Illegal username format!")
		}
	})

	t.Run("Should call checker function for valid username", func(t *testing.T) {
		var checkerFnCalled bool
		mockCheckerFn := func(c *Checker, ch *Check) {
			checkerFnCalled = true
			c.results <- ch
		}

		checker := &Checker{
			results:  make(chan *Check, 1),
			wg:       &sync.WaitGroup{},
			username: "test",
		}
		check := &Check{
			username: "test",
			site: &Site{
				regexCheck: `^[a-zA-Z0-9]+$`,
				checkerFn:  mockCheckerFn,
			},
		}

		checker.wg.Add(1)
		go checker.checkSite(check)
		checker.wg.Wait()

		if !checkerFnCalled {
			t.Errorf("checkSite() checkerFn not called")
		}
	})
}

func TestChecker_CreateClient(t *testing.T) {
	type fields struct {
		conf *CheckConfig
	}
	tests := []struct {
		name   string
		fields fields
	}{
		{
			name: "Should create a client with a nil proxy URL",
			fields: fields{
				conf: &CheckConfig{
					ProxyURL: nil,
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &Checker{
				conf: tt.fields.conf,
			}
			client := checker.CreateClient()
			if client == nil {
				t.Errorf("Checker.CreateClient() = nil, want not nil")
			}
		})
	}
}

func TestCheck_ProfileURL(t *testing.T) {
	type fields struct {
		site     *Site
		username string
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "Should return the correct profile URL",
			fields: fields{
				site: &Site{
					profileURL: "https://example.com/%s",
				},
				username: "test",
			},
			want: "https://example.com/test",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Check{
				site:     tt.fields.site,
				username: tt.fields.username,
			}
			if got := c.ProfileURL(); got != tt.want {
				t.Errorf("Check.ProfileURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheck_ProbeURL(t *testing.T) {
	type fields struct {
		site     *Site
		username string
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "Should return the correct probe URL",
			fields: fields{
				site: &Site{
					probeURL: "https://example.com/probe/%s",
				},
				username: "test",
			},
			want: "https://example.com/probe/test",
		},
		{
			name: "Should return the profile URL if probe URL is empty",
			fields: fields{
				site: &Site{
					profileURL: "https://example.com/%s",
				},
				username: "test",
			},
			want: "https://example.com/test",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Check{
				site:     tt.fields.site,
				username: tt.fields.username,
			}
			if got := c.ProbeURL(); got != tt.want {
				t.Errorf("Check.ProbeURL() = %v, want %v", got, tt.want)
			}
		})
	}
}
