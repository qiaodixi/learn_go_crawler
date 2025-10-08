package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create reader from input html body: %w", err)
	}

	var res = []string{}

	doc.Find("img[src]").Each(func(_ int, s *goquery.Selection) {
		src, found := s.Attr("src")
		if !found {
			return
		}

		src = strings.TrimSpace(src)
		if src == "" {
			return
		}

		u, err := url.Parse(src)
		if err != nil {
			fmt.Printf("can't parse the src %q: %v\n", src, err)
			return
		}

		resolved := baseURL.ResolveReference(u)

		res = append(res, resolved.String())
	})

	return res, nil
}
