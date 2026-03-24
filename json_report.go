package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

func writeJSONReport(pages map[string]PageData, filename string) error {
	keys := []string{}

	for k := range pages {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	orderedPages := []PageData{}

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
