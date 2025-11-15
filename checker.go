package main

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sync"
)

type resultChan chan *Check

type Check struct {
	site     *Site
	username string
	found    bool // Keeps username is found or not on the website
	failed   bool // Keeps check is success or not
	errorMsg string
	client   *http.Client
}

type CheckConfig struct {
	Verbose  bool
	ProxyURL *url.URL
}

type Checker struct {
	username string
	sites    []Site
	results  resultChan
	wg       *sync.WaitGroup
	conf     *CheckConfig
	client   *http.Client
}

// ProfileURL return profile url of username
func (c *Check) ProfileURL() string {
	return fmt.Sprintf(c.site.profileURL, c.username)
}

// ProbeURL return page which using for check existance of username
func (c *Check) ProbeURL() string {
	if c.site.probeURL != "" {
		return fmt.Sprintf(c.site.probeURL, c.username)
	}
	return fmt.Sprintf(c.site.profileURL, c.username)

}

func newChecker(username string, sites *[]Site, proxyURL *url.URL, verbose bool) *Checker {
	var client = &http.Client{}
	if *proxyURL != (url.URL{}) {
		transport := &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}
		client = &http.Client{
			Transport: transport,
		}
	}

	return &Checker{
		username: username,
		results:  make(resultChan),
		sites:    *sites,
		wg:       &sync.WaitGroup{},
		conf: &CheckConfig{
			Verbose:  verbose,
			ProxyURL: proxyURL,
		},
		client: client,
	}
}

// Check start checker goroutine for site
func (c *Checker) Check() {
	for i := 0; len(c.sites) > i; i++ {
		c.wg.Add(1)
		check := &Check{
			username: c.username,
			site:     &sites[i],
		}
		check.client = c.client

		go c.checkSite(check)
	}
	c.wg.Wait()
	close(c.results)
}

// Results gives check result channel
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

