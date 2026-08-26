package throttle

import (
	"context"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/engine"
)

type Executor struct {
	mailbox   *Mailbox
	transport *engine.CommandTransport
	history   *engine.CommandHistory
	mu        sync.Mutex
	completed uint64
	failed    uint64
}

func NewExecutor(mailbox *Mailbox, transport *engine.CommandTransport, history *engine.CommandHistory) *Executor {
	return &Executor{mailbox: mailbox, transport: transport, history: history}
}

func (e *Executor) Run(ctx context.Context) {
	for {
		command, err := e.mailbox.Next(ctx)
		if err != nil {
			return
		}
		e.execute(ctx, command)
	}
}

func (e *Executor) execute(ctx context.Context, command Command) {
	var feedback engine.DeviceFeedback
	var err error
	if command.Kind == CommandAbort {
		feedback, err = e.transport.SendAbort(ctx, engine.AbortMessage{
			Generation: command.Generation,
			Session:    command.Session,
		})
	} else {
		feedback, err = e.transport.SendThrottle(ctx, engine.ThrottleMessage{
			Percent: command.Percent,
			Session: command.Session,
		})
	}
	e.mu.Lock()
	if err != nil {
		e.failed++
	} else {
		e.completed++
		e.history.Add(engine.CommandRecord{
			OperationID: command.OperationID,
			Kind:        string(command.Kind),
			Sequence:    command.Generation,
			Feedback:    feedback,
			CompletedAt: time.Now().UTC(),
		})
	}
	e.mu.Unlock()
}

func (e *Executor) Counters() (uint64, uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.completed, e.failed
}
