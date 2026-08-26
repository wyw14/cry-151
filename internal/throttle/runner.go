package throttle

import (
	"context"
	"errors"
	"math"
	"time"
)

type Step struct {
	Percent  float64       `json:"percent"`
	Hold     time.Duration `json:"hold"`
	MaxDelta float64       `json:"max_delta"`
}

type Runner struct {
	mailbox *Mailbox
}

func NewRunner(mailbox *Mailbox) *Runner {
	return &Runner{mailbox: mailbox}
}

func (r *Runner) Execute(ctx context.Context, operationID string, session uint64, steps []Step) error {
	current := 0.0
	for _, step := range steps {
		if step.Percent < 0 || step.Percent > 100 || step.Hold < 0 {
			return errors.New("invalid throttle step")
		}
		if step.MaxDelta > 0 && math.Abs(step.Percent-current) > step.MaxDelta {
			return errors.New("throttle step exceeds maximum delta")
		}
		if err := r.mailbox.SubmitSetpoint(Command{
			OperationID: operationID,
			Session:     session,
			Percent:     step.Percent,
		}); err != nil {
			return err
		}
		current = step.Percent
		if step.Hold == 0 {
			continue
		}
		timer := time.NewTimer(step.Hold)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
	}
	return nil
}
