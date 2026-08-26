package abort

import (
	"context"
	"testing"

	"github.com/wyw14/cry-151/internal/engine"
)

func TestAbortGenerationKeepsFullWidthAcrossDeviceProtocol(t *testing.T) {
	device := engine.NewDevice("device-12")
	recovery := NewRecovery(engine.NewCommandTransport(device, 0))
	ctx := context.Background()
	first := Latch{OperationID: "run-12", Session: 77, Generation: 5, Reason: "first"}
	if _, err := recovery.Replay(ctx, first); err != nil {
		t.Fatal(err)
	}
	second := Latch{OperationID: "run-12", Session: 77, Generation: 1<<32 + 5, Reason: "second"}
	feedback, err := recovery.Replay(ctx, second)
	if err != nil {
		t.Fatalf("new full-width generation was rejected: %v", err)
	}
	if feedback.Generation != second.Generation || !feedback.Completed {
		t.Fatalf("unexpected feedback: %#v", feedback)
	}
}
