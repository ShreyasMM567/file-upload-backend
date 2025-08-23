package store

import (
	"sync"

	"github.com/ShreyasMM567/file-upload-backend/internal/types"
)

type MemoryStore struct {
	Mu   sync.RWMutex
	Data map[string]*types.UploadSession
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{Data: make(map[string]*types.UploadSession)}
}

func (m *MemoryStore) Get(id string) (*types.UploadSession, bool) {
	m.Mu.RLock()
	defer m.Mu.RUnlock()
	s, ok := m.Data[id]
	return s, ok
}

func (m *MemoryStore) Put(s *types.UploadSession) {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	m.Data[s.ID] = s
}
