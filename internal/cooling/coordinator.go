package cooling

import (
	"context"
	"sync"
)

type Controller struct {
	mu          sync.Mutex
	condition   *sync.Cond
	temperature float64
	threshold   float64
	revision    uint64
	observed    chan uint64
}

func NewController(initial, threshold float64) *Controller {
	controller := &Controller{
		temperature: initial,
		threshold:   threshold,
		observed:    make(chan uint64, 16),
	}
	controller.condition = sync.NewCond(&controller.mu)
	return controller
}

func (c *Controller) Update(temperature float64) uint64 {
	c.mu.Lock()
	c.temperature = temperature
	c.revision++
	revision := c.revision
	c.condition.Broadcast()
	c.mu.Unlock()
	return revision
}

func (c *Controller) WaitUntilCool(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			c.mu.Lock()
			c.condition.Broadcast()
			c.mu.Unlock()
		case <-done:
		}
	}()
	defer close(done)
	c.mu.Lock()
	defer c.mu.Unlock()
	for c.temperature > c.threshold {
		select {
		case c.observed <- c.revision:
		default:
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		c.condition.Wait()
	}
	return nil
}

func (c *Controller) WaitObservations() <-chan uint64 {
	return c.observed
}

func (c *Controller) State() (float64, float64, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.temperature, c.threshold, c.revision
}
