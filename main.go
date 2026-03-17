package main

import (
	"fmt"
	"os"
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
		crawlURL := args[0]
		fmt.Println("starting crawl of:", crawlURL)
		body, err := getHTML(crawlURL)

		if err != nil {
			fmt.Println("Couldn't read data from website", crawlURL)
		}

		fmt.Println(body)
	}
}
