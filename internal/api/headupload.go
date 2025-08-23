package api

import (
	"fmt"
	"net/http"

	"github.com/ShreyasMM567/file-upload-backend/internal/store"
	"github.com/ShreyasMM567/file-upload-backend/internal/utils"
	"github.com/gin-gonic/gin"
)

func HeadUploadHandler(store *store.RedisStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")
		session, ok, err := store.Get(sessionID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if !ok {
			c.JSON(404, gin.H{"error": "session not found"})
			return
		}

		session.Mu.Lock()
		highest := utils.HighestContiguous(session.Received)
		session.Mu.Unlock()

		c.Header("Range", fmt.Sprintf("bytes=0-%d", highest-1))
		c.Status(http.StatusOK)
	}
}
