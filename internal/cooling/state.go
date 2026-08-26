package cooling

import (
	"sync"
	"time"
)

type Sample struct {
	Temperature float64   `json:"temperature"`
	At          time.Time `json:"at"`
	Revision    uint64    `json:"revision"`
}

type History struct {
	mu       sync.RWMutex
	capacity int
	samples  []Sample
}

func NewHistory(capacity int) *History {
	if capacity < 1 {
		capacity = 1
	}
	return &History{capacity: capacity}
}

func (h *History) Add(sample Sample) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.samples = append(h.samples, sample)
	if len(h.samples) > h.capacity {
		h.samples = append([]Sample(nil), h.samples[len(h.samples)-h.capacity:]...)
	}
}

func (h *History) Samples() []Sample {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return append([]Sample(nil), h.samples...)
}
