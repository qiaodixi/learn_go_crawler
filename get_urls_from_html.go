package main

import (
	"fmt"
	"net/url"
	"strings"
	"github.com/PuerkitoBio/goquery"
)

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create reader from input html body: %w", err)
	}

	var res = []string{}

	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		href, found := s.Attr("href")
		if !found {
			return
		}

		href = strings.TrimSpace(href)
		if href == "" {
			return
		}

		u, err := url.Parse(href)
		if err != nil {
			fmt.Printf("can't parse the href %q: %v\n", href, err)
			return
		}

		resolved := baseURL.ResolveReference(u)

		res = append(res, resolved.String())
	})

	return res, nil
}