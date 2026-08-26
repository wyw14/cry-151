package telemetry

import (
	"context"
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

type Broker struct {
	mu          sync.RWMutex
	next        uint64
	subscribers map[uint64]chan model.TelemetryFrame
}

func NewBroker() *Broker {
	return &Broker{subscribers: make(map[uint64]chan model.TelemetryFrame)}
}

func (b *Broker) Subscribe(buffer int) (<-chan model.TelemetryFrame, func()) {
	if buffer < 1 {
		buffer = 1
	}
	b.mu.Lock()
	b.next++
	id := b.next
	channel := make(chan model.TelemetryFrame, buffer)
	b.subscribers[id] = channel
	b.mu.Unlock()
	once := sync.Once{}
	cancel := func() {
		once.Do(func() {
			b.mu.Lock()
			if existing, exists := b.subscribers[id]; exists {
				delete(b.subscribers, id)
				close(existing)
			}
			b.mu.Unlock()
		})
	}
	return channel, cancel
}

func (b *Broker) Consume(ctx context.Context, frame model.TelemetryFrame) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, subscriber := range b.subscribers {
		select {
		case subscriber <- frame.Clone():
		default:
		}
	}
	return nil
}

func (b *Broker) SubscriberCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.subscribers)
}
