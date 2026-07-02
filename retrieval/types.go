package retrieval

import "github.com/gin-gonic/gin"

type RetrievalInterface interface {
	Ask(c *gin.Context)
}
