package api

import (
	"fmt"
	"net/http"

	"github.com/ShreyasMM567/file-upload-backend/internal/store"
	"github.com/ShreyasMM567/file-upload-backend/internal/utils"
	"github.com/gin-gonic/gin"
)

func HeadUploadHandler(store *store.MemoryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")
		session, ok := store.Get(sessionID)
		if !ok {
			c.Status(http.StatusNotFound)
			return
		}

		session.Mu.Lock()
		highest := utils.HighestContiguous(session.Received)
		session.Mu.Unlock()

		c.Header("Range", fmt.Sprintf("bytes=0-%d", highest-1))
		c.Status(http.StatusOK)
	}
}
