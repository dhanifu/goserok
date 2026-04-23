package model

type Product struct {
	Name      string `json:"name"`
	Price     string `json:"price"`
	Rating    string `json:"rating"`
	SourceURL string `json:"source_url"`
	SiteName  string `json:"site_name"`
}
