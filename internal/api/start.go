package api

import (
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/ShreyasMM567/file-upload-backend/internal/store"
	"github.com/ShreyasMM567/file-upload-backend/internal/types"
	"github.com/ShreyasMM567/file-upload-backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func StartUploadHandler(store *store.MemoryStore, uploadDir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Filename  string `json:"filename"`
			TotalSize int64  `json:"totalSize"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		filename := utils.SanitizeName(req.Filename)
		sessionID := uuid.NewString()
		filePath := filepath.Join(uploadDir, sessionID+"_"+filename)

		// preallocate file
		if err := utils.PreallocateFile(filePath, req.TotalSize); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "preallocation failed", "detail": err.Error()})
			return
		}

		session := &types.UploadSession{
			ID:        sessionID,
			FilePath:  filePath,
			Filename:  filename,
			TotalSize: req.TotalSize,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Received:  []types.ByteRange{},
		}

		store.Put(session)

		c.JSON(http.StatusOK, gin.H{
			"sessionId": sessionID,
			"uploadUrl": fmt.Sprintf("%s/upload/%s", c.Request.Host, sessionID),
		})
	}
}
