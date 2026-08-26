package abort

import (
	"context"
	"time"

	"github.com/wyw14/cry-151/internal/engine"
)

type Recovery struct {
	transport *engine.CommandTransport
}

func NewRecovery(transport *engine.CommandTransport) *Recovery {
	return &Recovery{transport: transport}
}

func (r *Recovery) Replay(ctx context.Context, latch Latch) (engine.DeviceFeedback, error) {
	deadline, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return r.transport.SendAbort(deadline, engine.AbortMessage{
		Generation: latch.Generation,
		Session:    latch.Session,
	})
}

func (r *Recovery) Confirm(ctx context.Context, latch Latch) bool {
	feedback, err := r.Replay(ctx, latch)
	if err == engine.ErrDuplicateGeneration {
		return true
	}
	return err == nil && feedback.Completed && feedback.Throttle == 0
}
