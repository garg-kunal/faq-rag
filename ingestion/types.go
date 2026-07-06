package ingestion

import (
	_ "embed"
)

type IngestionInterface interface {
	LoadDocuments()
}

//go:embed faq.json
var faqJSON []byte

type FAQItem struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type FAQData struct {
	MainEntity []FAQItem `json:"mainEntity"`
}
