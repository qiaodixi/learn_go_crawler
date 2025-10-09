package main

import (
	"fmt"
	"net/url"
)

type PageData struct {
	URL            string
	H1             string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
}

func extractPageData(html, pageURL string) PageData {
	parsedUrl, err := url.Parse(pageURL)
	if err != nil {
		panic(fmt.Errorf("couldn't parse input URL: %v", err))
	}

	urls, err := getURLsFromHTML(html, parsedUrl)
	if err != nil {
		panic(fmt.Errorf("couldn't get urls from html"))
	}

	images, err := getImagesFromHTML(html, parsedUrl)
	if err != nil {
		panic(fmt.Errorf("couldn't get images from html"))
	}

	return PageData{
		URL:            parsedUrl.String(),
		H1:             getH1FromHTML(html),
		FirstParagraph: getFirstParagraphFromHTML(html),
		OutgoingLinks:  urls,
		ImageURLs:      images,
	}
}
