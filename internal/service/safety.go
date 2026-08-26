package service

import (
	"context"
	"sync"

	"github.com/wyw14/cry-151/internal/model"
	"github.com/wyw14/cry-151/internal/telemetry"
)

type SafetyFanout struct {
	consumers []telemetry.Consumer
	mu        sync.Mutex
	processed uint64
}

func NewSafetyFanout(consumers ...telemetry.Consumer) *SafetyFanout {
	return &SafetyFanout{consumers: append([]telemetry.Consumer(nil), consumers...)}
}

func (f *SafetyFanout) Consume(ctx context.Context, frame model.TelemetryFrame) error {
	for _, consumer := range f.consumers {
		if err := consumer.Consume(ctx, frame.Clone()); err != nil {
			return err
		}
	}
	f.mu.Lock()
	f.processed++
	f.mu.Unlock()
	return nil
}

func (f *SafetyFanout) Processed() uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.processed
}
