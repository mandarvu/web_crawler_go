package main

import (
	"fmt"
	"net/url"
	"os"
	"sync"
)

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
			concurrencyControl: make(chan struct{}, 1),
			wg:                 sync.WaitGroup{},
		}

		pages := make(map[string]int)

		conf.crawlPage(crawlURL, crawlURL, pages)

		for normalizedURL, count := range pages {
			fmt.Printf("%d - %s\n", count, normalizedURL)
		}
	}
}
