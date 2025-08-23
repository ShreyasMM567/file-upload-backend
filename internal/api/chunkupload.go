package api

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ShreyasMM567/file-upload-backend/internal/store"
	"github.com/ShreyasMM567/file-upload-backend/internal/types"
	"github.com/ShreyasMM567/file-upload-backend/internal/utils"
	"github.com/gin-gonic/gin"
)

func UploadChunkHandler(store *store.MemoryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")
		session, ok := store.Get(sessionID)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}

		contentRange := c.GetHeader("Content-Range")
		// Format: bytes start-end/total
		if !strings.HasPrefix(contentRange, "bytes ") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing or invalid Content-Range"})
			return
		}
		var start, end, total int64
		_, err := fmt.Sscanf(contentRange, "bytes %d-%d/%d", &start, &end, &total)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid Content-Range"})
			return
		}

		if total != session.TotalSize {
			c.JSON(http.StatusBadRequest, gin.H{"error": "total size mismatch"})
			return
		}

		// Read body
		data, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read body"})
			return
		}
		if int64(len(data)) != end-start+1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "chunk size mismatch"})
			return
		}

		// Write chunk at offset
		f, err := os.OpenFile(session.FilePath, os.O_RDWR, 0644)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
			return
		}
		defer f.Close()

		_, err = f.WriteAt(data, start)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to write chunk"})
			return
		}

		// Update received ranges
		session.Mu.Lock()
		session.Received = append(session.Received, types.ByteRange{Start: start, End: end})
		session.Received = utils.MergeRanges(session.Received)
		session.UpdatedAt = time.Now()
		session.Mu.Unlock()

		status := "partial"
		if utils.HighestContiguous(session.Received) >= session.TotalSize {
			status = "complete"
		}

		c.JSON(http.StatusOK, gin.H{"status": status})
	}
}
