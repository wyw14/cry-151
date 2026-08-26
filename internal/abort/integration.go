package abort

import (
	"context"
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

type Integration struct {
	coordinator *Coordinator
	mu          sync.Mutex
	threshold   float64
	requests    uint64
}

func NewIntegration(coordinator *Coordinator, threshold float64) *Integration {
	return &Integration{coordinator: coordinator, threshold: threshold}
}

func (i *Integration) Consume(ctx context.Context, frame model.TelemetryFrame) error {
	if frame.Vibration <= i.threshold {
		return nil
	}
	i.mu.Lock()
	i.requests++
	i.mu.Unlock()
	return i.coordinator.RequestAbort(ctx, "vibration limit exceeded")
}

func (i *Integration) Requests() uint64 {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.requests
}
