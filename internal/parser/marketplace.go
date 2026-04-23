package parser

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Product struct {
	Name  string
	Price string
}

func ParseMarketplace(html string) []Product {
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
	var items []Product

	// Selector Tokopedia (Contoh)
	doc.Find("[data-testid='master-product-card']").Each(func(i int, s *goquery.Selection) {
		name := s.Find("[data-testid='spnSRPProdName']").Text()
		price := s.Find("[data-testid='spnSRPProdPrice']").Text()

		if name != "" {
			items = append(items, Product{Name: name, Price: price})
		}
	})

	return items
}
