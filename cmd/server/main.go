package main

import (
	"fmt"
	"os"
	"time"

	"github.com/ShreyasMM567/file-upload-backend/internal/api"
	"github.com/ShreyasMM567/file-upload-backend/internal/store"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// ------------------ Windows-safe preallocation ------------------

// ------------------ Helpers ------------------

// merge contiguous ranges

// highest contiguous byte for resume

// sanitize filename

// ------------------ Handlers ------------------

// ------------------ Main ------------------

func main() {
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		panic(err)
	}

	store := store.NewRedisStore("localhost:6379", "", 0, 24*time.Hour)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"POST", "PUT", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Content-Range"},
		ExposeHeaders:    []string{"Range"},
		AllowCredentials: true,
	}))

	// Handlers
	r.POST("/start", api.StartUploadHandler(store, uploadDir))
	r.PUT("/upload/:sessionId", api.UploadChunkHandler(store))
	r.HEAD("/upload/:sessionId", api.HeadUploadHandler(store))
	r.POST("/complete/:sessionId", api.CompleteUploadHandler(store))

	fmt.Println("Server running on :8080")
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
