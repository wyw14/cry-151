package abort

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/throttle"
)

func TestAbortCommandCannotBeCoalescedByThrottleUpdate(t *testing.T) {
	mailbox := throttle.NewMailbox()
	mailbox.SubmitAbort(throttle.Command{OperationID: "run-2", Session: 9, Generation: 41, Reason: "limit"})
	err := mailbox.SubmitSetpoint(throttle.Command{OperationID: "run-2", Session: 9, Percent: 62})
	if !errors.Is(err, throttle.ErrAbortLatched) {
		t.Fatalf("ordinary setpoint was accepted after abort latch: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	command, err := mailbox.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if command.Kind != throttle.CommandAbort || command.Percent != 0 || command.Generation != 41 {
		t.Fatalf("unexpected first command: %#v", command)
	}
}
