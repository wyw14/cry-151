package abort

import (
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type Latch struct {
	OperationID string    `json:"operation_id"`
	Session     uint64    `json:"session"`
	Generation  uint64    `json:"generation"`
	Reason      string    `json:"reason"`
	LatchedAt   time.Time `json:"latched_at"`
}

type LatchStore struct {
	mu      sync.RWMutex
	latches map[string]Latch
}

func NewLatchStore() *LatchStore {
	return &LatchStore{latches: make(map[string]Latch)}
}

func (s *LatchStore) Put(latch Latch) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, exists := s.latches[latch.OperationID]; exists && latch.Generation <= current.Generation {
		return false
	}
	s.latches[latch.OperationID] = latch
	return true
}

func (s *LatchStore) Get(operationID string) (Latch, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	latch, exists := s.latches[operationID]
	return latch, exists
}

func (s *LatchStore) Interlocks() []model.InterlockStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.InterlockStatus, 0, len(s.latches))
	for _, latch := range s.latches {
		result = append(result, model.InterlockStatus{
			ID:        "abort-" + latch.OperationID,
			Name:      "emergency stop latch",
			Engaged:   true,
			Reason:    latch.Reason,
			UpdatedAt: latch.LatchedAt,
		})
	}
	return result
}
