package api

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/ShreyasMM567/file-upload-backend/internal/store"
	"github.com/gin-gonic/gin"
)

type CompleteRequest struct {
	FileHash string `json:"fileHash"` // SHA-256 hash from frontend
}

func CompleteUploadHandler(store *store.RedisStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")

		// Get session from Redis
		session, ok, err := store.Get(sessionID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}

		// Parse JSON body
		var req CompleteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		// Open uploaded file
		f, err := os.Open(session.FilePath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
			return
		}
		defer f.Close()

		// Compute SHA-256 using streaming
		hash := sha256.New()
		buf := make([]byte, 1024*1024) // 1 MB buffer
		if _, err := io.CopyBuffer(hash, f, buf); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to compute hash"})
			return
		}
		serverHash := hex.EncodeToString(hash.Sum(nil))

		// Compare with frontend hash
		if serverHash != req.FileHash {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":     "hash_mismatch",
				"serverHash": serverHash,
			})
			return
		}

		// Mark session as completed in Redis
		session.Completed = true
		session.UpdatedAt = time.Now()
		if err := store.Update(session); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update session in redis"})
			return
		}

		// Optionally, delete session from Redis after success
		_ = store.Delete(sessionID)

		c.JSON(http.StatusOK, gin.H{
			"status":     "complete",
			"serverHash": serverHash,
		})
	}
}
