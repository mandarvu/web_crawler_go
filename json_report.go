package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/mandarvu/web_crawler_go/internal/extract"
)

func writeJSONReport(pages map[string]extract.PageData, filename string) error {
	keys := []string{}

	for k := range pages {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	orderedPages := []extract.PageData{}

	for _, key := range keys {
		orderedPages = append(orderedPages, pages[key])
	}

	data, err := json.MarshalIndent(orderedPages, "", "  ")
	if err != nil {
		return fmt.Errorf("could not marshal the JSON: %v", err)
	}

	os.WriteFile(filename, data, 0o644)

	return nil
}
