package telemetry

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

var ErrCaptureBackpressure = errors.New("capture consumer is saturated")

type Consumer interface {
	Consume(context.Context, model.TelemetryFrame) error
}

type Hub struct {
	safety       Consumer
	capture      Consumer
	safetyQueue  chan model.TelemetryFrame
	captureQueue chan model.TelemetryFrame
	mu           sync.Mutex
	dropped      uint64
	lastError    error
}

func NewHub(safety, capture Consumer, queueSize int) *Hub {
	if queueSize < 1 {
		queueSize = 1
	}
	return &Hub{
		safety:       safety,
		capture:      capture,
		safetyQueue:  make(chan model.TelemetryFrame, queueSize),
		captureQueue: make(chan model.TelemetryFrame, queueSize),
	}
}

func (h *Hub) Run(ctx context.Context) {
	go h.runConsumer(ctx, h.safetyQueue, h.safety)
	go h.runConsumer(ctx, h.captureQueue, h.capture)
}

func (h *Hub) Publish(ctx context.Context, frame model.TelemetryFrame) error {
	select {
	case h.safetyQueue <- frame.Clone():
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case h.captureQueue <- frame.Clone():
		return nil
	default:
		h.mu.Lock()
		h.dropped++
		h.lastError = ErrCaptureBackpressure
		h.mu.Unlock()
		return ErrCaptureBackpressure
	}
}

func (h *Hub) runConsumer(ctx context.Context, queue <-chan model.TelemetryFrame, consumer Consumer) {
	for {
		select {
		case frame := <-queue:
			deadline, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := consumer.Consume(deadline, frame)
			cancel()
			if err != nil {
				h.mu.Lock()
				h.lastError = err
				h.mu.Unlock()
			}
		case <-ctx.Done():
			return
		}
	}
}

func (h *Hub) Status() (uint64, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.dropped, h.lastError
}
