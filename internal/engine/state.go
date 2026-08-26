package engine

import (
	"sync"
	"time"
)

type CommandRecord struct {
	OperationID string         `json:"operation_id"`
	Kind        string         `json:"kind"`
	Sequence    uint64         `json:"sequence"`
	Feedback    DeviceFeedback `json:"feedback"`
	CompletedAt time.Time      `json:"completed_at"`
}

type CommandHistory struct {
	mu       sync.RWMutex
	capacity int
	records  []CommandRecord
}

func NewCommandHistory(capacity int) *CommandHistory {
	if capacity < 1 {
		capacity = 1
	}
	return &CommandHistory{capacity: capacity}
}

func (h *CommandHistory) Add(record CommandRecord) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = append(h.records, record)
	if len(h.records) > h.capacity {
		h.records = append([]CommandRecord(nil), h.records[len(h.records)-h.capacity:]...)
	}
}

func (h *CommandHistory) Recent() []CommandRecord {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return append([]CommandRecord(nil), h.records...)
}
