package throttle

import (
	"context"
	"testing"
)

// TestMailboxAbortSurvivesLateSetpoint reproduces the vibration-override fault:
// once an abort is latched, a delayed setpoint (e.g. a 62% command still in
// flight from the ramp runner) must be rejected instead of overwriting the
// queued fuel-cutoff. Before the fix, SubmitAbort never wrote the latched map,
// so SubmitSetpoint's ErrAbortLatched guard was dead and the abort was
// silently replaced by the late throttle.
func TestMailboxAbortSurvivesLateSetpoint(t *testing.T) {
	const op = "op-1"
	mailbox := NewMailbox()

	// Vibration trips the abort latch and queues fuel cutoff.
	mailbox.SubmitAbort(Command{OperationID: op, Session: 7, Generation: 1, Reason: "vibration limit exceeded"})

	// A late 62% setpoint races in after the abort was latched.
	err := mailbox.SubmitSetpoint(Command{OperationID: op, Session: 7, Generation: 2, Percent: 62})
	if err != ErrAbortLatched {
		t.Fatalf("late setpoint after abort must be rejected with ErrAbortLatched, got %v", err)
	}

	// The abort latch must be observable.
	if gen, latched := mailbox.Latched(op); !latched || gen != 1 {
		t.Fatalf("expected latch generation 1, got %d, latched=%v", gen, latched)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// The actuator's next command must be the fuel-cutoff abort, not the
	// rejected 62%. Before the fix the late setpoint overwrote the abort in
	// the pending slot, so the executor drained and sent the 62% command.
	first, err := mailbox.Next(ctx)
	if err != nil {
		t.Fatalf("next failed: %v", err)
	}
	if first.Kind != CommandAbort || first.Percent != 0 || first.Generation != 1 {
		t.Fatalf("expected abort(0%%, gen=1), got kind=%s percent=%v gen=%d", first.Kind, first.Percent, first.Generation)
	}
}
