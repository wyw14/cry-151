package engine

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrTransportClosed = errors.New("engine transport closed")

type CommandTransport struct {
	mu      sync.RWMutex
	device  *Device
	closed  bool
	latency time.Duration
}

func NewCommandTransport(device *Device, latency time.Duration) *CommandTransport {
	return &CommandTransport{device: device, latency: latency}
}

func (t *CommandTransport) SendAbort(ctx context.Context, message AbortMessage) (DeviceFeedback, error) {
	if err := t.wait(ctx); err != nil {
		return DeviceFeedback{}, err
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.closed {
		return DeviceFeedback{}, ErrTransportClosed
	}
	return t.device.ApplyAbort(EncodeAbortMessage(message), time.Now())
}

func (t *CommandTransport) SendThrottle(ctx context.Context, message ThrottleMessage) (DeviceFeedback, error) {
	if err := t.wait(ctx); err != nil {
		return DeviceFeedback{}, err
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.closed {
		return DeviceFeedback{}, ErrTransportClosed
	}
	return t.device.ApplyThrottle(EncodeThrottleMessage(message), time.Now())
}

func (t *CommandTransport) wait(ctx context.Context) error {
	if t.latency <= 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	}
	timer := time.NewTimer(t.latency)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t *CommandTransport) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.closed = true
}
