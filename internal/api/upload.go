package api

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func UploadChunk(c *gin.Context) {
	chunkDir := filepath.Join("internal", "storage", "chunks")
	fileName := c.PostForm("fileName")
	chunkIndex := c.PostForm("chunkIndex")
	file, header, err := c.Request.FormFile("file")

	if header.Size == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Empty file uploaded",
			"chunk":   chunkIndex,
		})
		log.Println("Empty file uploaded")
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Error retrieving chunk",
			"chunk":   chunkIndex,
		})
		log.Println("Error retrieving chunk: ", chunkIndex)
		return
	}

	defer file.Close()

	/* Saving the file chunk */

	os.MkdirAll(chunkDir, os.ModePerm)

	chunkPath := filepath.Join(chunkDir, fmt.Sprintf("%s.part%03s", fileName, chunkIndex))
	out, err := os.Create(chunkPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Could not upload chunk",
			"chunk":   chunkIndex,
		})
		log.Println("Could not upload chunk: ", chunkIndex)
		return
	}
	defer out.Close()

	_, err = out.ReadFrom(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Error writing chunk",
			"chunk":   chunkIndex,
		})
		log.Println("Error writing chunk: ", chunkIndex)
		return
	}

	// c.JSON(http.StatusOK, gin.H{
	// 	"message": "Chunk uploaded successfully",
	// 	"chunk":   chunkIndex,
	// })
	log.Println("Uploaded chunk: ", chunkIndex)

}
