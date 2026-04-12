// Package normalize to normalise urls
package normalize

import (
	"errors"
	"net/url"
	"strings"
)

func NormalizeURL(urlStr string) (string, error) {
	u, err := url.Parse(urlStr)
	if err != nil {
		return "", errors.New("couldn't parse URL")
	}

	normalized := u.Host + u.Path

	normalized = strings.ToLower(normalized)

	normalized = strings.TrimSuffix(normalized, "/")

	return normalized, nil
}
