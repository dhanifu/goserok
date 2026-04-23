package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/dhanifu/goserok/internal/engine"
	"github.com/dhanifu/goserok/internal/exporter"
	"github.com/dhanifu/goserok/internal/parser"
)

func main() {
	site := flag.String("site", "quotes", "Target site (quotes/tokopedia)")
	url := flag.String("url", "http://quotes.toscrape.com/", "URL to scrape")
	mode := flag.String("mode", "fast", "fast (colly) or power (chromedp)")
	flag.Parse()

	var html string
	var err error

	fmt.Printf("🚀 Running GoSerok in [%s] mode for %s...\n", *mode, *site)

	if *mode == "power" {
		waitEl := ".quote"
		if *site == "tokopedia" {
			waitEl = "[data-testid='master-product-card']"
		}

		html, err = engine.FetchWithBrowser(*url, waitEl)
	} else {
		log.Fatal("Engine fast belum diimplementasi di struktur baru ini")
	}

	if err != nil {
		log.Fatalf("Gagal ambil data: %v", err)
	}

	// Parsing
	products := parser.ParseHTML(*site, html)

	// Export
	fileName := fmt.Sprintf("result_%s.json", *site)
	exporter.ToJSON(fileName, products)

	fmt.Printf("✨ Berhasil nyerok %d data! File disimpan di %s\n", len(products), fileName)
}
