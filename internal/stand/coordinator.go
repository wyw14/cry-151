package stand

import (
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type Coordinator struct {
	registry  *Registry
	interlock *Interlock
}

func NewCoordinator(registry *Registry, interlock *Interlock) *Coordinator {
	return &Coordinator{registry: registry, interlock: interlock}
}

func (c *Coordinator) Snapshot(at time.Time) Snapshot {
	return c.registry.Snapshot(at)
}

func (c *Coordinator) Equipment(at time.Time) []model.Equipment {
	snapshot := c.registry.Snapshot(at)
	return snapshot.DeviceList()
}

func (c *Coordinator) Interlocks(at time.Time) []model.InterlockStatus {
	return c.interlock.Evaluate(at)
}

func (c *Coordinator) Permit(at time.Time) error {
	return c.interlock.Permit(at)
}
