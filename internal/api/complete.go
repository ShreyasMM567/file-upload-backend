package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type CompleteRequest struct {
	TotalChunks int    `json:"totalChunks"`
	FileName    string `json:"fileName"`
}

func CompleteUpload(c *gin.Context) {
	chunkDir := filepath.Join("internal", "storage", "chunks")
	finalDir := filepath.Join("internal", "storage", "final")
	var req CompleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		log.Println("Failed to parse merge request for: ", req.FileName)
		return
	}
	totalChunks := req.TotalChunks
	fileName := req.FileName

	if totalChunks == 0 || fileName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Missing totalChunks or fileName",
		})
		log.Println("Missing chunk or filename")
		return
	}

	os.MkdirAll(finalDir, os.ModePerm)
	finalPath := filepath.Join(finalDir, fileName)

	out, err := os.Create(finalPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Failed to create final merged file",
		})
		log.Println("Failed to create merged file")
		return
	}
	defer out.Close()

	for i := 0; i < totalChunks; i++ {
		chunkPath := filepath.Join(chunkDir, fmt.Sprintf("%s.part%03d", fileName, i))
		fmt.Printf("Looking for chunk: %s\n", chunkPath) // DEBUG

		in, err := os.Open(chunkPath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Missing chunk",
				"chunk":   i,
				"err":     err,
			})
			log.Println("Missing chunk: ", i)
			return
		}

		_, err = io.Copy(out, in)
		in.Close()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Error merging chunk",
				"chunk":   i,
				"err":     err,
			})
			return
		}
	}

	for i := 0; i < totalChunks; i++ {
		chunkPath := filepath.Join(chunkDir, fmt.Sprintf("%s.part%03d", fileName, i))
		if err := os.Remove(chunkPath); err != nil {
			log.Printf("Failed to delete chunk %s: %v", chunkPath, err)
		} else {
			log.Printf("Deleted chunk: %s", chunkPath)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "File reassembled successfully",
		"data": gin.H{"file": fileName,
			"filePath": finalPath},
	})
}
