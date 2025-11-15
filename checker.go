package main

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sync"
)

type resultChan chan *Check

// Check represents the result of a single check for a specific site.
type Check struct {
	site     *Site
	username string
	found    bool // Keeps username is found or not on the website
	failed   bool // Keeps check is success or not
	errorMsg string
}

// CheckConfig stores the configuration for the checker.
type CheckConfig struct {
	Verbose  bool
	ProxyURL *url.URL
}

// Checker manages the process of checking for a username across multiple sites.
type Checker struct {
	username string
	sites    []Site
	results  resultChan
	wg       *sync.WaitGroup
	conf     *CheckConfig
}

// ProfileURL returns the URL of the user's profile on a specific site.
func (c *Check) ProfileURL() string {
	return fmt.Sprintf(c.site.profileURL, c.username)
}

// ProbeURL returns the URL to be checked for the existence of the username.
func (c *Check) ProbeURL() string {
	if c.site.probeURL != "" {
		return fmt.Sprintf(c.site.probeURL, c.username)
	}
	return fmt.Sprintf(c.site.profileURL, c.username)

}

// newChecker creates a new Checker instance.
//
// username is the username to check.
// sites is a slice of sites to check.
// proxyURL is the URL of the proxy to use.
// verbose is a flag to enable verbose mode.
func newChecker(username string, sites *[]Site, proxyURL *url.URL, verbose bool) *Checker {
	return &Checker{
		username: username,
		results:  make(resultChan),
		sites:    *sites,
		wg:       &sync.WaitGroup{},
		conf: &CheckConfig{
			Verbose:  verbose,
			ProxyURL: proxyURL,
		},
	}
}

// Check starts the checking process. It iterates over the sites and
// starts a goroutine for each site.
func (c *Checker) Check() {
	for i := 0; len(c.sites) > i; i++ {
		c.wg.Add(1)
		check := &Check{
			username: c.username,
			site:     &sites[i],
		}

		go c.checkSite(check)
	}
	c.wg.Wait()
	close(c.results)
}

// Results returns the channel of check results.
func (c *Checker) Results() resultChan {
	return c.results
}

func (c *Checker) checkSite(check *Check) {
	defer c.wg.Done()

	if check.site.regexCheck != "" {
		match, _ := regexp.MatchString(check.site.regexCheck, c.username)
		if !match {
			check.errorMsg = "Illegal username format!"
			c.results <- check
			return
		}
	}

	check.site.checkerFn(c, check)
}

// CreateClient creates a new HTTP client. If a proxy is configured,
// the client will be configured to use it.
func (checker *Checker) CreateClient() *http.Client {
	var client = &http.Client{}
	if checker.conf.ProxyURL != nil && *checker.conf.ProxyURL != (url.URL{}) {
		//adding the proxy settings to the Transport object
		transport := &http.Transport{
			Proxy: http.ProxyURL(checker.conf.ProxyURL),
		}

		//adding the Transport object to the http Client
		client = &http.Client{
			Transport: transport,
		}
	}

	return client
}
