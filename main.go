package main

import (
	"fmt"
	"net/url"
	"os"
	"sync"
)

const maxConcurrencyControl int = 10

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	} else if len(args) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	} else {
		rawURL := args[0]
		fmt.Println("starting crawl of:", rawURL)

		crawlURL, err := url.Parse(rawURL)
		if err != nil {
			fmt.Printf("Could not start crawl of %s: %v", crawlURL, err)
		}

		// Intilalizing config struct

		conf := config{
			pages:              make(map[string]PageData),
			baseURL:            crawlURL,
			mu:                 &sync.Mutex{},
			concurrencyControl: make(chan struct{}, maxConcurrencyControl),
			wg:                 &sync.WaitGroup{},
		}

		conf.crawlPage(crawlURL.String())
		conf.wg.Wait()

		for urls, page := range conf.pages {
			fmt.Printf("Data found on %s:\t%s\n", urls, page.Heading)
		}
	}
}
