package abort

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/journal"
	"github.com/wyw14/cry-151/internal/throttle"
)

var ErrNoActiveOperation = errors.New("no active operation is bound to abort coordinator")

type Coordinator struct {
	mu          sync.Mutex
	mailbox     *throttle.Mailbox
	latches     *LatchStore
	journal     *journal.Store
	operationID string
	session     uint64
	generation  uint64
	observer    func(Latch)
}

func NewCoordinator(mailbox *throttle.Mailbox, latches *LatchStore, journalStore *journal.Store) *Coordinator {
	return &Coordinator{mailbox: mailbox, latches: latches, journal: journalStore}
}

func (c *Coordinator) Bind(operationID string, session uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.operationID = operationID
	c.session = session
}

func (c *Coordinator) SetObserver(observer func(Latch)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.observer = observer
}

func (c *Coordinator) RequestAbort(ctx context.Context, reason string) error {
	c.mu.Lock()
	if c.operationID == "" {
		c.mu.Unlock()
		return ErrNoActiveOperation
	}
	c.generation++
	latch := Latch{
		OperationID: c.operationID,
		Session:     c.session,
		Generation:  c.generation,
		Reason:      reason,
		LatchedAt:   time.Now().UTC(),
	}
	observer := c.observer
	c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if !c.latches.Put(latch) {
		return nil
	}
	c.mailbox.SubmitAbort(throttle.Command{
		OperationID: latch.OperationID,
		Session:     latch.Session,
		Generation:  latch.Generation,
		Reason:      latch.Reason,
	})
	_, err := c.journal.Append(latch.OperationID, "abort-latched", latch)
	if err != nil {
		return err
	}
	if observer != nil {
		observer(latch)
	}
	return nil
}

func (c *Coordinator) CurrentGeneration() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.generation
}
