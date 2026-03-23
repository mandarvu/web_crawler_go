package main

import (
	"fmt"
	"net/url"
	"sync"
)

type config struct {
	pages              map[string]PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 sync.WaitGroup
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	rawBaseDomain := getDomain(cfg.baseURL.String())
	rawCurrentDomain := getDomain(rawCurrentURL)

	if rawCurrentDomain != rawBaseDomain {
		return
	}

	rawCurrentURLNorm, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Println("Could not normalize URL", err)
		return
	}

	if !cfg.addPageVisit(rawCurrentURLNorm) {
		return
	}

	pageHTML, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Println("Could not get HTML from the page: ", err)
		return
	}

	fmt.Println("Successfully extracted HTML from", rawCurrentURL)
	fmt.Println("Extracting page contents...")

	pageData := extractPageData(pageHTML, rawCurrentURL)

	fmt.Println("Successfully extracted page data from", pageData.URL)

	// fmt.Println(pageData)

	if len(pageData.OutgoingLinks) == 0 {
		fmt.Println("reached the end with: ", pageData.URL)
		return
	}

	for _, link := range pageData.OutgoingLinks[1:] {
		crawlPage(rawCurrentURL, link, pages)
	}
}

func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	_, ok := cfg.pages[normalizedURL]
	return !ok
}

func getDomain(urlstring string) string {
	if raw, err := url.Parse(urlstring); err != nil {
		fmt.Println("couldn't parse URL: ", err)
		return ""
	} else {
		return raw.Hostname()
	}
}
