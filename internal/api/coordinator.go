package api

import (
	"context"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type StreamCoordinator struct {
	idle        time.Duration
	mu          sync.Mutex
	allocations uint64
	delivered   uint64
}

func NewStreamCoordinator(idle time.Duration) *StreamCoordinator {
	if idle <= 0 {
		idle = 30 * time.Second
	}
	return &StreamCoordinator{idle: idle}
}

func (c *StreamCoordinator) Serve(ctx context.Context, frames <-chan model.TelemetryFrame, emit func(model.TelemetryFrame) error) error {
	timer := time.NewTimer(c.idle)
	c.mu.Lock()
	c.allocations++
	c.mu.Unlock()
	defer timer.Stop()
	for {
		select {
		case frame, open := <-frames:
			if !open {
				return nil
			}
			if err := emit(frame); err != nil {
				return err
			}
			c.mu.Lock()
			c.delivered++
			c.mu.Unlock()
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(c.idle)
		case <-timer.C:
			return context.DeadlineExceeded
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (c *StreamCoordinator) Stats() (uint64, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.allocations, c.delivered
}
