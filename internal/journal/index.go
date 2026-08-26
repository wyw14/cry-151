package journal

import (
	"sort"
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

type CaptureCatalog struct {
	mu      sync.RWMutex
	indexes map[string][]model.CaptureIndex
}

func NewCaptureCatalog() *CaptureCatalog {
	return &CaptureCatalog{indexes: make(map[string][]model.CaptureIndex)}
}

func (c *CaptureCatalog) Commit(index model.CaptureIndex) {
	c.mu.Lock()
	defer c.mu.Unlock()
	items := append(c.indexes[index.OperationID], index)
	sort.Slice(items, func(i, j int) bool {
		return items[i].Segment < items[j].Segment
	})
	c.indexes[index.OperationID] = items
}

func (c *CaptureCatalog) List(operationID string) []model.CaptureIndex {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]model.CaptureIndex(nil), c.indexes[operationID]...)
}

func (c *CaptureCatalog) Last(operationID string) (model.CaptureIndex, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	items := c.indexes[operationID]
	if len(items) == 0 {
		return model.CaptureIndex{}, false
	}
	return items[len(items)-1], true
}
