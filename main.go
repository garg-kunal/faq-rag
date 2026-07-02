package main

import (
	"faq-rag-pipeline/ingestion"
	"faq-rag-pipeline/internal/database"
	"faq-rag-pipeline/internal/llm"
	"faq-rag-pipeline/retrieval"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {

	dsService := database.InitDatabaseService()

	if err := dsService.CreateTable(); err != nil {
		log.Fatalf("Unable to create tables %v", err)
	}

	if err := dsService.CreateHnswIndex(); err != nil {
		log.Fatalf("Unable to create HNSW Index %v", err)
	}

	//init LLM Service
	llmService := llm.InitLLMService()

	//Init Router
	r := gin.Default()
	r.LoadHTMLGlob("./templates/*.html")

	//init ingestion service
	ingestService := ingestion.InitService(dsService.DB, llmService)
	ingestService.LoadDocuments()

	//init retrieval
	rsService := retrieval.InitRetrievalService(llmService, dsService.DB, r)
	rsService.InitRoutes()

	port := os.Getenv("PORT")

	log.Printf("Starting Server on port %s...", port)
	r.Run(":" + port)
}
