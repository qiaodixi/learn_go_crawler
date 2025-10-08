package main

import "net/url"

func normalizeURL(input string) (string, error) {
	url, err := url.Parse(input)
	if err != nil {
		return input, err
	}

	return url.Host + url.Path, nil
}
