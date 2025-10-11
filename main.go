package main

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
)

func main() {
	argsWithProg := os.Args[1:]
	argLen := len(argsWithProg)
	slog.Info("Dixi#debug", "args", argsWithProg, "len", argLen)

	if argLen < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	} else if argLen > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	} else {
		urlString := argsWithProg[0]
		fmt.Printf("starting crawl\n%s", urlString)
		// fmt.Println(getHTML(urlString))
		// crawlPage(urlString, urlString, make(map[string]int))
		parallelCrawl(urlString)
	}
}

func getHTML(rawURL string) (string, error) {
	req, err := http.NewRequest("GET", rawURL, nil)

	if err != nil {
		return "", fmt.Errorf("cant create request")
	}

	req.Header.Set("User-Agent", "BootCrawler/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("cant call http get")
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("got 400+ error from http client, err: %w", err)
	}

	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		return "", fmt.Errorf("header contains wrong content-type, header: %v", resp.Header)
	}

	if resp.StatusCode == 200 {
		bytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("can't read through BODY")
		}
		return string(bytes), nil
	} else {
		return "", fmt.Errorf("got none-200 response code")
	}
}

func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	stdCurrentUrl, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("[drop] malformed currentUrl: %s\n", rawCurrentURL)
		return
	}
	stdBaseUrl, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("[drop] malformed baseUrl: %s\n", rawBaseURL)
		return
	}

	if stdCurrentUrl.Hostname() != stdBaseUrl.Hostname() {
		fmt.Printf("[drop] != domain base: %v, curr: %v\n", stdBaseUrl, stdCurrentUrl)
		return
	}

	stdCurrentUrlStr := stdCurrentUrl.String()

	if pages[stdCurrentUrlStr] > 0 {
		pages[stdCurrentUrlStr] = pages[stdCurrentUrlStr] + 1
		return
	} else {
		pages[stdCurrentUrlStr] = 1
	}

	html, err := getHTML(stdCurrentUrlStr)

	if err != nil {
		fmt.Printf("[drop] cant get html from: %v\n", stdCurrentUrl)
	}

	pd := extractPageData(html, stdCurrentUrlStr)

	for idx, outgoingLink := range pd.OutgoingLinks {
		fmt.Printf("[%d/%d]......crawling......base: %v, curr: %v\n",
			idx, len(pd.OutgoingLinks), stdCurrentUrlStr, outgoingLink)
		crawlPage(stdCurrentUrlStr, outgoingLink, pages)
	}
}

func parallelCrawl(inputUrl string) {
	cfg := config{
		pages:              make(map[string]PageData),
		concurrencyControl: make(chan struct{}, 3),
		wg:                 &sync.WaitGroup{},
		mu:                 &sync.Mutex{},
	}

	cfg.wg.Add(1)
	go cfg.crawlpage(inputUrl)

	cfg.wg.Wait()
	close(cfg.concurrencyControl)
}

func (cfg *config) crawlpage(rawcurrenturl string) {
	defer cfg.wg.Done()

	stdCurrentUrl, err := url.Parse(rawcurrenturl)
	if err != nil {
		fmt.Printf("[drop] malformed currentUrl: %s\n", rawcurrenturl)
		return
	}

	stdCurrentUrlStr := stdCurrentUrl.String()

	if !cfg.addPageVisit(stdCurrentUrlStr) {
		return
	}

	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
	}()

	html, err := getHTML(stdCurrentUrlStr)

	if err != nil {
		fmt.Printf("[drop] cant get html from: %v\n", stdCurrentUrl)
		return
	}

	pd := extractPageData(html, stdCurrentUrlStr)

	cfg.mu.Lock()
	cfg.pages[stdCurrentUrlStr] = pd
	cfg.mu.Unlock()

	for idx, outgoingLink := range pd.OutgoingLinks {
		outgoingLinkUrl, err := url.Parse(outgoingLink)
		if err != nil {
			fmt.Printf("[drop] malformed outgoing: %s\n", rawcurrenturl)
			continue
		}

		if stdCurrentUrl.Hostname() != outgoingLinkUrl.Hostname() {
			fmt.Printf("[drop] != domain base: %v, curr: %v\n", stdCurrentUrlStr, outgoingLink)
			continue
		}

		fmt.Printf("[%d/%d]......crawling......base: %v, curr: %v\n",
			idx, len(pd.OutgoingLinks), stdCurrentUrlStr, outgoingLink)

		cfg.wg.Add(1)
		go cfg.crawlpage(outgoingLink)
	}
}

func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	cfg.mu.Lock()         // 🔒 加锁
	defer cfg.mu.Unlock() // 🔓
	_, exists := cfg.pages[normalizedURL]
	if exists {
		return false
	} else {
		cfg.pages[normalizedURL] = PageData{}
		return true
	}
}
