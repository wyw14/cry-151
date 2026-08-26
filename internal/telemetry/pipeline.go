package telemetry

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

type Pipeline struct {
	receiver  *Receiver
	reorderer *Reorderer
	hub       *Hub
	mu        sync.Mutex
	stale     uint64
}

func NewPipeline(receiver *Receiver, reorderer *Reorderer, hub *Hub) *Pipeline {
	return &Pipeline{receiver: receiver, reorderer: reorderer, hub: hub}
}

func (p *Pipeline) Start(ctx context.Context) {
	p.hub.Run(ctx)
}

func (p *Pipeline) Ingest(ctx context.Context, payload []byte) (model.TelemetryFrame, error) {
	frame, err := p.receiver.Decode(payload)
	if err != nil {
		return model.TelemetryFrame{}, err
	}
	ordered, accepted := p.reorderer.Accept(frame)
	if !accepted {
		p.mu.Lock()
		p.stale++
		p.mu.Unlock()
		return model.TelemetryFrame{}, nil
	}
	if err := p.hub.Publish(ctx, ordered); err != nil && !errors.Is(err, ErrCaptureBackpressure) {
		return model.TelemetryFrame{}, err
	}
	return ordered, nil
}

func (p *Pipeline) Counters() (uint64, uint64, uint64) {
	received, rejected := p.receiver.Counters()
	p.mu.Lock()
	defer p.mu.Unlock()
	return received, rejected, p.stale
}
