package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func writeCSVRport(pages map[string]PageData, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to write file to %s, err:%w", filename, err)
	}
	defer f.Close()

	writer := csv.NewWriter(f)
	defer writer.Flush()

	if err := writer.Write([]string{"page_url", "h1", "first_paragraph", "outgoing_link_urls", "image_urls"}); err != nil {
		return fmt.Errorf("failed to write header to %s, err:%w", filename, err)
	}

	for _, v := range pages {
		buffer := []string{
			v.URL,
			v.H1,
			v.FirstParagraph,
			strings.Join(v.OutgoingLinks, ";"),
			strings.Join(v.ImageURLs, ";"),
		}

		err := writer.Write(buffer)

		if err != nil {
			fmt.Printf("failed to write row to %s, err:%v\n", filename, err)
		}
	}

	return writer.Error()
}
