package main

import (
	"errors"
	"net/url"
	"strings"
)

func normalizeURL(urlStr string) (string, error) {
	u, err := url.Parse(urlStr)
	if err != nil {
		return "", errors.New("couldn't parse URL")
	}

	normalized := u.Host + u.Path

	normalized = strings.ToLower(normalized)

	normalized = strings.TrimSuffix(normalized, "/")

	return normalized, nil
}
