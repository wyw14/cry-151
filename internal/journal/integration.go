package journal

import "github.com/wyw14/cry-151/internal/model"

type Coordinator struct {
	store   *Store
	catalog *CaptureCatalog
}

func NewCoordinator(store *Store, catalog *CaptureCatalog) *Coordinator {
	return &Coordinator{store: store, catalog: catalog}
}

func (c *Coordinator) Append(operationID, kind string, value any) (model.Event, error) {
	return c.store.Append(operationID, kind, value)
}

func (c *Coordinator) Replay(operationID string, after uint64) ([]model.Event, error) {
	return c.store.Replay(operationID, after)
}

func (c *Coordinator) Recent(limit int) []model.Event {
	return c.store.Recent(limit)
}

func (c *Coordinator) CommitCapture(index model.CaptureIndex) {
	c.catalog.Commit(index)
}

func (c *Coordinator) Captures(operationID string) []model.CaptureIndex {
	return c.catalog.List(operationID)
}
