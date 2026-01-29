// utils.go
package main

import (
	"net/url"
	"strings"
)

func normalizeURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	u.Fragment = ""
	q := u.Query()
	u.RawQuery = q.Encode()

	return u.String()
}

func isHTML(contentType string) bool {
	return strings.Contains(strings.ToLower(contentType), "text/html")
}

func mergeUnique(slice1, slice2 []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)

	for _, s := range slice1 {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}

	for _, s := range slice2 {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}

	return result
}

func limitSlice(slice []string, max int) []string {
	if len(slice) <= max {
		return slice
	}
	return slice[:max]
}

func parseHeaders(headerStr string) map[string]string {
	headers := make(map[string]string)
	if headerStr == "" {
		return headers
	}

	pairs := strings.Split(headerStr, ",")
	for _, pair := range pairs {
		parts := strings.SplitN(pair, ":", 2)
		if len(parts) == 2 {
			headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}

	return headers
}
