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

func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	rawBaseDomain := getDomain(rawBaseURL)
	rawCurrentDomain := getDomain(rawCurrentURL)

	if rawCurrentDomain != rawBaseDomain {
		return
	}

	rawCurrentURLNorm, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Println("Could not normalize URL", err)
		return
	}

	_, ok := pages[rawCurrentURLNorm]

	if !ok {
		pages[rawCurrentURLNorm] = 1
	} else {
		pages[rawCurrentURLNorm]++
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

func getDomain(urlstring string) string {
	raw, err := url.Parse(urlstring)
	if err != nil {
		fmt.Println("couldn't parse URL: ", err)
	}

	return raw.Hostname()
}
