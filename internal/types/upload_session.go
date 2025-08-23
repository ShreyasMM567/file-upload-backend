package types

import (
	"sync"
	"time"
)

type UploadSession struct {
	ID        string      `json:"id"`
	FilePath  string      `json:"filePath"`
	Filename  string      `json:"filename"`
	TotalSize int64       `json:"totalSize"`
	Received  []ByteRange `json:"received"`
	Completed bool        `json:"completed"`
	CreatedAt time.Time   `json:"createdAt"`
	UpdatedAt time.Time   `json:"updatedAt"`

	Mu sync.Mutex `json:"-"`
}
