package telemetry

import (
	"testing"

	"github.com/wyw14/cry-151/internal/model"
)

func TestTelemetryReorderContinuesAcrossSequenceWrap(t *testing.T) {
	reorderer := NewReorderer()
	var last uint64
	for _, sequence := range []uint16{65534, 65535, 0, 1} {
		frame, accepted := reorderer.Accept(model.TelemetryFrame{Source: "rack-wrap", Sequence: sequence})
		if !accepted {
			t.Fatalf("new sequence %d was rejected", sequence)
		}
		if frame.Extended <= last && last != 0 {
			t.Fatalf("extended sequence regressed from %d to %d", last, frame.Extended)
		}
		last = frame.Extended
	}
	if last != 65537 {
		t.Fatalf("unexpected extended sequence after wrap: %d", last)
	}
}
