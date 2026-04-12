package main

import (
	"fmt"
	"net/url"
	"sync"

	"github.com/mandarvu/web_crawler_go/internal/extract"
	"github.com/mandarvu/web_crawler_go/internal/normalize"
)

type config struct {
	pages              map[string]extract.PageData
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
		cfg.wg.Done()
	}()

	if cfg.maxPageCountExceeded() {
		return
	}

	rawBaseDomain := getDomain(cfg.baseURL.String())
	rawCurrentDomain := getDomain(rawCurrentURL)

	if rawCurrentDomain != rawBaseDomain {
		return
	}

	rawCurrentURLNorm, err := normalize.NormalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Println("Could not normalize URL", err)
		return
	}

	if !cfg.addPageVisit(rawCurrentURLNorm) {
		return
	}

	pageHTML, err := extract.GetHTML(rawCurrentURL)
	if err != nil {
		fmt.Println("Could not get HTML from the page: ", err)
		return
	}

	fmt.Println("Successfully extracted HTML from", rawCurrentURL)
	fmt.Println("Extracting page contents...")

	pageData := extract.ExtractPageData(pageHTML, rawCurrentURL)

	fmt.Println("Successfully extracted page data from", pageData.URL)

	cfg.updatePageMap(rawCurrentURLNorm, pageData)

	if len(pageData.OutgoingLinks) == 0 {
		fmt.Println("reached the end with: ", pageData.URL)
		return
	}

	for _, link := range pageData.OutgoingLinks {
		cfg.wg.Add(1)
		go cfg.crawlPage(link)
	}
}

func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	_, ok := cfg.pages[normalizedURL]

	if !ok {
		cfg.pages[normalizedURL] = extract.PageData{}
	}

	return !ok
}

func (cfg *config) updatePageMap(normURL string, page extract.PageData) {
	fmt.Println("updating map with", normURL)
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	cfg.pages[normURL] = page
}

func (cfg *config) maxPageCountExceeded() bool {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	l := len(cfg.pages)

	return l >= cfg.maxPages
}

func getDomain(urlstring string) string {
	if raw, err := url.Parse(urlstring); err != nil {
		fmt.Println("couldn't parse URL: ", err)
		return ""
	} else {
		return raw.Hostname()
	}
}
