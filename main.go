package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"

	"github.com/mandarvu/web_crawler_go/internal/extract"
)

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	} else if len(args) > 3 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	} else {
		rawURL := args[0]
		maxConcurrencyControl, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Printf("Non integer number of goroutines provided: %v", err)
		}

		maxPageNum, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Printf("Non integer number of max pages provided: %v", err)
		}

		fmt.Println("starting crawl of:", rawURL)

		crawlURL, err := url.Parse(rawURL)
		if err != nil {
			fmt.Printf("Could not start crawl of %s: %v", crawlURL, err)
		}

		// Intilalizing config struct

		conf := config{
			pages:              make(map[string]extract.PageData),
			baseURL:            crawlURL,
			mu:                 &sync.Mutex{},
			concurrencyControl: make(chan struct{}, maxConcurrencyControl),
			wg:                 &sync.WaitGroup{},
			maxPages:           maxPageNum,
		}

		conf.wg.Add(1)
		conf.crawlPage(crawlURL.String())
		conf.wg.Wait()

		writeJSONReport(conf.pages, "report.json")
	}
}
