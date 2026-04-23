package parser

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/dhanifu/goserok/pkg/model"
)

func ParseHTML(site string, html string) []model.Product {
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
	var results []model.Product

	switch site {
	case "tokopedia":
		doc.Find("[data-testid='master-product-card']").Each(func(i int, s *goquery.Selection) {
			results = append(results, model.Product{
				Name:     s.Find("[data-testid='spnSRPProdName']").Text(),
				Price:    s.Find("[data-testid='spnSRPProdPrice']").Text(),
				SiteName: "Tokopedia",
			})
		})
	case "quotes":
		doc.Find(".quote").Each(func(i int, s *goquery.Selection) {
			results = append(results, model.Product{
				Name:     s.Find(".text").Text(),
				Price:    s.Find(".author").Text(),
				SiteName: "QuotesToScrape",
			})
		})
	}
	return results
}
