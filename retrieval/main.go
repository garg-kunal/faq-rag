package retrieval

import (
	"database/sql"
	"faq-rag-pipeline/internal/llm"
	"net/http"

	"github.com/gin-gonic/gin"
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
	return nil
}
