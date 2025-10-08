package main

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func normalizeURL(input string) (string, error) {
	url, err := url.Parse(input)
	if err != nil {
		return input, err
	}

	return url.Host + url.Path, nil
}

func getH1FromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		panic(err)
	}

	return doc.Find("h1").First().Text()
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		panic(err)
	}

	if sel := doc.Find("main p"); sel.Length() > 0 {
		return sel.First().Text()
	}

	return doc.Find("p").Text()
}
