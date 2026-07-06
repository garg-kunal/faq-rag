package ingestion

import (
	"database/sql"
	"encoding/json"
	"faq-rag-pipeline/internal/llm"
	"fmt"
	"log"
	"strings"

	"github.com/pgvector/pgvector-go"
)

type IngestionService struct {
	db  *sql.DB
	llm *llm.LLMService
}

var _ IngestionInterface = new(IngestionService)

func InitService(db *sql.DB, llm *llm.LLMService) *IngestionService {
	return &IngestionService{db: db, llm: llm}
}

func (is *IngestionService) LoadDocuments() {
	var faqData FAQData
	if err := json.Unmarshal(faqJSON, &faqData); err != nil {
		log.Fatalf("Failed to parse embedded faq.json: %v", err)
	}

	for _, item := range faqData.MainEntity {
		question := strings.TrimSpace(item.Name)
		answer := strings.TrimSpace(item.Text)
		if question == "" || answer == "" {
			continue
		}

		// Combine Q&A as the text chunk to provide rich context to the LLM
		chunkText := fmt.Sprintf("Question: %s\nAnswer: %s", question, answer)

		vec, err := is.llm.EmbedText(chunkText)
		if err != nil {
			log.Printf("Skipping FAQ item '%s' due to embed error: %v", question, err)
			continue
		}

		_, err = is.db.Exec("INSERT INTO knowledge_base (content, embedding) VALUES ($1, $2)", chunkText, pgvector.NewVector(vec))
		if err != nil {
			log.Printf("DB insert error for FAQ item '%s': %v", question, err)
		}
	}
	log.Println("Auto-ingestion complete!")
}
