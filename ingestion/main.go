package ingestion

import (
	"database/sql"
	"faq-rag-pipeline/internal/llm"
)

type IngestionService struct {
	db  *sql.DB
	llm *llm.LLMService
}

var _ IngestionInterface = new(IngestionService)

func InitService(db *sql.DB, llm *llm.LLMService) *IngestionService {
	return &IngestionService{db: db, llm: llm}
}

func (is *IngestionService) LoadDocuments() error {
	return nil
}
