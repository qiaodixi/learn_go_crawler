package main

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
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
		fmt.Println(getHTML(urlString))
	}
}

func getHTML(rawURL string) (string, error) {
	req, err := http.NewRequest("GET", rawURL, nil)

	if err != nil {
		panic(err)
	}

	req.Header.Add("User-Agent", "BootCrawler/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("got 400+ error from http client, err: %w", err)
	}

	if resp.Header.Get("content-type") != "text/html" {
		return "", fmt.Errorf("header contains wrong content-type, header: %v", resp.Header)
	}

	if resp.StatusCode == 200 {
		bytes, err := io.ReadAll(resp.Body)
		if err != nil {
			panic(err)
		}
		return string(bytes), nil
	} else {
		return "", fmt.Errorf("got none-200 response code")
	}
}
