package throttle

import (
	"context"
	"errors"
	"sync"
)

var ErrAbortLatched = errors.New("abort is latched for operation")

type CommandKind string

const (
	CommandSetpoint CommandKind = "setpoint"
	CommandAbort    CommandKind = "abort"
)

type Command struct {
	Kind        CommandKind
	OperationID string
	Session     uint64
	Generation  uint64
	Percent     float64
	Reason      string
}

type Mailbox struct {
	mu      sync.Mutex
	changed chan struct{}
	safety  []Command
	latest  map[string]Command
	latched map[string]uint64
}

func NewMailbox() *Mailbox {
	return &Mailbox{
		changed: make(chan struct{}, 1),
		latest:  make(map[string]Command),
		latched: make(map[string]uint64),
	}
}

func (m *Mailbox) SubmitSetpoint(command Command) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.latched[command.OperationID]; exists {
		return ErrAbortLatched
	}
	command.Kind = CommandSetpoint
	m.latest[command.OperationID] = command
	m.notify()
	return nil
}

func (m *Mailbox) SubmitAbort(command Command) {
	m.mu.Lock()
	defer m.mu.Unlock()
	command.Kind = CommandAbort
	command.Percent = 0
	// Latch the operation so any setpoint submitted after the abort (e.g. a
	// late 62% command from the ramp runner) is rejected instead of
	// overwriting the queued fuel-cutoff. Without this, SubmitSetpoint's
	// ErrAbortLatched guard is dead and the abort is dropped on the floor.
	m.latched[command.OperationID] = command.Generation
	m.latest[command.OperationID] = command
	m.notify()
}

func (m *Mailbox) Next(ctx context.Context) (Command, error) {
	for {
		m.mu.Lock()
		if len(m.safety) > 0 {
			command := m.safety[0]
			m.safety = append([]Command(nil), m.safety[1:]...)
			m.mu.Unlock()
			return command, nil
		}
		for operationID, command := range m.latest {
			delete(m.latest, operationID)
			m.mu.Unlock()
			return command, nil
		}
		m.mu.Unlock()
		select {
		case <-m.changed:
		case <-ctx.Done():
			return Command{}, ctx.Err()
		}
	}
}

func (m *Mailbox) Reset(operationID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.latest, operationID)
	delete(m.latched, operationID)
}

func (m *Mailbox) Latched(operationID string) (uint64, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	generation, exists := m.latched[operationID]
	return generation, exists
}

func (m *Mailbox) notify() {
	select {
	case m.changed <- struct{}{}:
	default:
	}
}
