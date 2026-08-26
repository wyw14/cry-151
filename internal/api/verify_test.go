package api

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

func TestTelemetryStreamUsesSingleResettableIdleTimer(t *testing.T) {
	coordinator := NewStreamCoordinator(time.Second)
	frames := make(chan model.TelemetryFrame, 8)
	for sequence := 0; sequence < 8; sequence++ {
		frames <- model.TelemetryFrame{Source: "rack", Sequence: uint16(sequence)}
	}
	close(frames)
	if err := coordinator.Serve(context.Background(), frames, func(model.TelemetryFrame) error { return nil }); err != nil {
		t.Fatal(err)
	}
	allocations, delivered := coordinator.Stats()
	if allocations != 1 || delivered != 8 {
		t.Fatalf("unexpected timer and delivery counts: %d, %d", allocations, delivered)
	}
}
