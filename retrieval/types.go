package retrieval

import "github.com/gin-gonic/gin"

type RetrievalInterface interface {
	Ask(c *gin.Context)
}

type AskReq struct {
	Query string `json:"query" form:"query" binding:"required"`
}

type SearchResult struct {
	ID    int
	Text  string
	Score int // Used for our local reranker
}
