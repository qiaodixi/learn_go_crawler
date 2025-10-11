package main

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

func main() {
	argsWithProg := os.Args[1:]
	argLen := len(argsWithProg)

	if argLen < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	} else if argLen < 2 {
		fmt.Println("missing maxpages or workers")
		os.Exit(1)
	} else {
		urlString := argsWithProg[0]
		workers, _ := strconv.Atoi(argsWithProg[1])
		maxpages, _ := strconv.Atoi(argsWithProg[2])
		filename := "report.csv"
		fmt.Printf("starting crawl\n%s, with workers: %d, maxPages: %d\n", urlString, workers, maxpages)

		cfg := parallelCrawl(urlString, workers, maxpages)

		crawledPageUrls := slices.Collect(maps.Keys(cfg.pages))
		fmt.Printf("finished.... total crawl pages: \n%s\n", strings.Join(crawledPageUrls, "\n"))
		fmt.Printf("start writing csv.... file: %s \n", filename)
		writeCSVRport(cfg.pages, filename)
		fmt.Printf("finished writing...")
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

func parallelCrawl(inputUrl string, workers, maxpages int) *config {
	cfg := config{
		maxpages:           maxpages,
		pages:              make(map[string]PageData),
		concurrencyControl: make(chan struct{}, workers),
		wg:                 &sync.WaitGroup{},
		mu:                 &sync.Mutex{},
	}

	cfg.wg.Add(1)
	go cfg.crawlpage(inputUrl)

	cfg.wg.Wait()
	close(cfg.concurrencyControl)

	return &cfg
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
		fmt.Printf("[drop] drop: %v, exceeds max or already visited.....\n", stdCurrentUrl)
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
			// fmt.Printf("[drop] malformed outgoing: %s\n", rawcurrenturl)
			continue
		}

		if stdCurrentUrl.Hostname() != outgoingLinkUrl.Hostname() {
			// fmt.Printf("[drop] != domain base: %v, curr: %v\n", stdCurrentUrlStr, outgoingLink)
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

	if !exists {
		if len(cfg.pages) < cfg.maxpages {
			// fmt.Printf("current visited pages: %v, reach max pages config: %d\n", cfg.pages, cfg.maxpages)
			cfg.pages[normalizedURL] = PageData{}
			return true
		}
	}
	return false
}
