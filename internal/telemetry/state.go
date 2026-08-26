package telemetry

import (
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

type sourceSequence struct {
	initialized bool
	last        uint16
	extended    uint64
}

type Reorderer struct {
	mu      sync.Mutex
	sources map[string]sourceSequence
}

func NewReorderer() *Reorderer {
	return &Reorderer{sources: make(map[string]sourceSequence)}
}

func (r *Reorderer) Accept(frame model.TelemetryFrame) (model.TelemetryFrame, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state := r.sources[frame.Source]
	if !state.initialized {
		state.initialized = true
		state.last = frame.Sequence
		state.extended = uint64(frame.Sequence)
		frame.Extended = state.extended
		r.sources[frame.Source] = state
		return frame, true
	}
	delta := int16(frame.Sequence - state.last)
	if delta <= 0 {
		return model.TelemetryFrame{}, false
	}
	state.extended += uint64(uint16(frame.Sequence - state.last))
	state.last = frame.Sequence
	frame.Extended = state.extended
	r.sources[frame.Source] = state
	return frame, true
}

func (r *Reorderer) Reset(source string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sources, source)
}
