package retrieval

import (
	"database/sql"
	"faq-rag-pipeline/internal/llm"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pgvector/pgvector-go"
)

type RetrievalService struct {
	llm    *llm.LLMService
	db     *sql.DB
	router *gin.Engine
}

var _ RetrievalInterface = new(RetrievalService)

func InitRetrievalService(llm *llm.LLMService, db *sql.DB, router *gin.Engine) *RetrievalService {

	return &RetrievalService{
		router: router,
		db:     db,
		llm:    llm,
	}

}

func (rs *RetrievalService) InitRoutes() {
	rg := rs.router.Group("/llm")
	rg.GET("/ask", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	rg.POST("/ask", rs.Ask)
}

func (rs *RetrievalService) Ask(c *gin.Context) {
	var reqData AskReq

	err := c.ShouldBind(&reqData)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	vec, err := rs.llm.EmbedText(reqData.Query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	rows, err := rs.db.Query(`
		SELECT id, content 
		FROM knowledge_base 
		ORDER BY embedding <=> $1 
		LIMIT 10
	`, pgvector.NewVector(vec))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})
		return
	}
	defer rows.Close()

	var retrieved []SearchResult
	for rows.Next() {
		var res SearchResult
		rows.Scan(&res.ID, &res.Text)
		retrieved = append(retrieved, res)
	}

	top3Chunks := rerankResults(reqData.Query, retrieved)

	answer, err := rs.llm.CompleteText(finalPrompt(reqData.Query, top3Chunks))
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to generate AI response"})
		return
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"question":               reqData.Query,
		"answer":                 answer,
		"retrieved_context_used": top3Chunks,
	})

}
