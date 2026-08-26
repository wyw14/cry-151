package telemetry

import (
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

// sequenceHalf is half of the 16-bit sequence space (32768). A forward step
// smaller than this is treated as a real advance; anything at or beyond it
// is a backward jump or out-of-range reorder.
const sequenceHalf = 1 << 15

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
	// Treat the 16-bit sequence space as circular: delta is the forward step
	// modulo 65536. A step in (0, sequenceHalf) is a real advance — including
	// the 65535 -> 0 wraparound — so the extended counter keeps climbing past
	// 65535 instead of snapping back to 0. A delta of zero is a duplicate and a
	// delta at or beyond sequenceHalf is a backward jump or an ambiguous hop,
	// both of which are rejected as stale just like the original <= last check.
	delta := uint16(frame.Sequence - state.last)
	if delta == 0 || delta >= sequenceHalf {
		return model.TelemetryFrame{}, false
	}
	state.extended += uint64(delta)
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
