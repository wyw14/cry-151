package run

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/abort"
	"github.com/wyw14/cry-151/internal/calibration"
	"github.com/wyw14/cry-151/internal/capture"
	"github.com/wyw14/cry-151/internal/engine"
	"github.com/wyw14/cry-151/internal/journal"
	"github.com/wyw14/cry-151/internal/model"
	"github.com/wyw14/cry-151/internal/stand"
	"github.com/wyw14/cry-151/internal/throttle"
)

var ErrOperationActive = errors.New("another operation is active")

type Coordinator struct {
	mu          sync.Mutex
	states      *StateStore
	interlock   *stand.Interlock
	calibration *calibration.Manager
	sessions    *engine.SessionManager
	captures    *capture.Manager
	mailbox     *throttle.Mailbox
	abort       *abort.Coordinator
	journal     *journal.Store
	contexts    map[string]context.CancelFunc
}

func NewCoordinator(
	states *StateStore,
	interlock *stand.Interlock,
	calibrationManager *calibration.Manager,
	sessions *engine.SessionManager,
	captures *capture.Manager,
	mailbox *throttle.Mailbox,
	abortCoordinator *abort.Coordinator,
	journalStore *journal.Store,
) *Coordinator {
	return &Coordinator{
		states:      states,
		interlock:   interlock,
		calibration: calibrationManager,
		sessions:    sessions,
		captures:    captures,
		mailbox:     mailbox,
		abort:       abortCoordinator,
		journal:     journalStore,
		contexts:    make(map[string]context.CancelFunc),
	}
}

func (c *Coordinator) Start(ctx context.Context, engineSerial string) (model.Operation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, _, exists := c.states.Active(); exists {
		return model.Operation{}, ErrOperationActive
	}
	now := time.Now().UTC()
	if err := c.interlock.Permit(now); err != nil {
		return model.Operation{}, err
	}
	profile, err := c.calibration.Current(ctx)
	if err != nil {
		return model.Operation{}, err
	}
	session := c.sessions.Connect(engineSerial, now)
	operation := c.states.Create(engineSerial, c.interlockStand(), profile.RevisionID, session, now)
	operationContext, cancel := context.WithCancel(context.Background())
	c.contexts[operation.ID] = cancel
	writer, err := c.captures.Start(operation.ID, 256*1024)
	if err != nil {
		cancel()
		return model.Operation{}, err
	}
	_ = writer
	c.abort.Bind(operation.ID, session.WireID)
	operation, err = c.states.Transition(operation.ID, model.PhaseArmed, now)
	if err != nil {
		cancel()
		return model.Operation{}, err
	}
	operation, err = c.states.Transition(operation.ID, model.PhaseIdle, now)
	if err != nil {
		cancel()
		return model.Operation{}, err
	}
	_, err = c.journal.Append(operation.ID, "operation-started", operation)
	if err != nil {
		cancel()
		return model.Operation{}, err
	}
	go c.watchContext(operationContext, operation.ID)
	return operation, nil
}

func (c *Coordinator) SetThrottle(ctx context.Context, operationID string, percent float64) (model.Operation, error) {
	operation, session, exists := c.states.Active()
	if !exists || operation.ID != operationID {
		return model.Operation{}, ErrOperationNotFound
	}
	if percent < 0 || percent > 100 {
		return model.Operation{}, errors.New("throttle must be between 0 and 100")
	}
	if operation.Phase == model.PhaseIdle {
		var err error
		operation, err = c.states.Transition(operationID, model.PhaseRamping, time.Now())
		if err != nil {
			return model.Operation{}, err
		}
	}
	if err := c.mailbox.SubmitSetpoint(throttle.Command{
		OperationID: operationID,
		Session:     session.WireID,
		Generation:  mustNext(c.sessions, session.ID),
		Percent:     percent,
	}); err != nil {
		return model.Operation{}, err
	}
	operation, err := c.states.UpdateThrottle(operationID, percent, time.Now())
	if err != nil {
		return model.Operation{}, err
	}
	_, err = c.journal.Append(operationID, "throttle-requested", map[string]float64{"percent": percent})
	return operation, err
}

func mustNext(sessions *engine.SessionManager, sessionID string) uint64 {
	sequence, err := sessions.Next(sessionID)
	if err != nil {
		return 0
	}
	return sequence
}

func (c *Coordinator) Stop(ctx context.Context, operationID string, reason string) (model.Operation, error) {
	operation, session, exists := c.states.Active()
	if !exists || operation.ID != operationID {
		return model.Operation{}, ErrOperationNotFound
	}
	if reason == "" {
		reason = "operator stop"
	}
	if err := c.abort.RequestAbort(ctx, reason); err != nil {
		return model.Operation{}, err
	}
	c.mu.Lock()
	cancel := c.contexts[operationID]
	delete(c.contexts, operationID)
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	cancelled, stopCancel := context.WithCancel(ctx)
	stopCancel()
	if err := c.captures.Finalize(cancelled, operationID, 3*time.Second); err != nil {
		return model.Operation{}, fmt.Errorf("final index: %w", err)
	}
	current, _ := c.states.Get(operationID)
	if current.Phase != model.PhaseAborting {
		current, _ = c.states.Transition(operationID, model.PhaseAborting, time.Now())
	}
	current, err := c.states.Transition(operationID, model.PhaseCooling, time.Now())
	if err != nil {
		return model.Operation{}, err
	}
	if err := c.sessions.Close(session.ID, time.Now()); err != nil {
		return model.Operation{}, err
	}
	_, err = c.journal.Append(operationID, "operation-cooling", current)
	return current, err
}

func (c *Coordinator) Complete(operationID string) (model.Operation, error) {
	operation, err := c.states.Transition(operationID, model.PhaseComplete, time.Now())
	if err != nil {
		return model.Operation{}, err
	}
	c.mailbox.Reset(operationID)
	_, err = c.journal.Append(operationID, "operation-complete", operation)
	return operation, err
}

func (c *Coordinator) CurrentPhase() model.RunPhase {
	return c.states.CurrentPhase()
}

func (c *Coordinator) Operations() []model.Operation {
	return c.states.List()
}

func (c *Coordinator) interlockStand() string {
	statuses := c.interlock.Evaluate(time.Now())
	if len(statuses) == 0 {
		return "stand-unknown"
	}
	return "stand-alpha"
}

func (c *Coordinator) watchContext(ctx context.Context, operationID string) {
	<-ctx.Done()
	_, _ = c.journal.Append(operationID, "operation-context-closed", map[string]string{"status": "closed"})
}
