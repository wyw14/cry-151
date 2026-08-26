package telemetry

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

var ErrDatagramTruncated = errors.New("telemetry datagram truncated")

type Receiver struct {
	maxDatagram int
	frames      sync.Pool
	mu          sync.Mutex
	received    uint64
	rejected    uint64
}

func NewReceiver(maxDatagram int) *Receiver {
	if maxDatagram < fixedPayloadSize {
		maxDatagram = fixedPayloadSize
	}
	receiver := &Receiver{maxDatagram: maxDatagram}
	receiver.frames.New = func() any {
		return &model.TelemetryFrame{Channels: make(map[string]float64)}
	}
	return receiver
}

func (r *Receiver) Decode(payload []byte) (model.TelemetryFrame, error) {
	if len(payload) > r.maxDatagram {
		r.record(false)
		return model.TelemetryFrame{}, ErrDatagramTruncated
	}
	frame := r.frames.Get().(*model.TelemetryFrame)
	frame.Reset()
	err := decodeFrame(payload, frame)
	if err != nil {
		r.frames.Put(frame)
		r.record(false)
		return model.TelemetryFrame{}, err
	}
	result := frame.Clone()
	r.frames.Put(frame)
	r.record(true)
	return result, nil
}

func (r *Receiver) record(accepted bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if accepted {
		r.received++
	} else {
		r.rejected++
	}
}

func (r *Receiver) Counters() (uint64, uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.received, r.rejected
}
