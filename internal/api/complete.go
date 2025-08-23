package api

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"

	"github.com/ShreyasMM567/file-upload-backend/internal/store"
	"github.com/gin-gonic/gin"
)

type CompleteRequest struct {
	FileHash string `json:"fileHash"` // SHA-256 hash from frontend
}

func CompleteUploadHandler(store *store.MemoryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")

		// Get session
		session, ok := store.Get(sessionID)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}

		// Parse hash from client
		var req CompleteRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		// Open the file
		f, err := os.Open(session.FilePath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
			return
		}
		defer f.Close()

		// Compute SHA-256
		hash := sha256.New()
		if _, err := io.Copy(hash, f); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash file"})
			return
		}
		serverHash := hex.EncodeToString(hash.Sum(nil))

		// Compare
		if serverHash != req.FileHash {
			c.JSON(http.StatusBadRequest, gin.H{"status": "hash mismatch", "serverHash": serverHash})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "complete", "serverHash": serverHash})
	}
}
