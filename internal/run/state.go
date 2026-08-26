package run

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-151/internal/engine"
	"github.com/wyw14/cry-151/internal/model"
)

var ErrOperationNotFound = errors.New("operation not found")

type StateStore struct {
	mu         sync.RWMutex
	operations map[string]*model.Operation
	sessions   map[string]engine.Session
	active     string
}

func NewStateStore() *StateStore {
	return &StateStore{
		operations: make(map[string]*model.Operation),
		sessions:   make(map[string]engine.Session),
	}
}

func (s *StateStore) Create(engineSerial, standID, revisionID string, session engine.Session, at time.Time) model.Operation {
	s.mu.Lock()
	defer s.mu.Unlock()
	operation := &model.Operation{
		ID:           uuid.NewString(),
		EngineSerial: engineSerial,
		StandID:      standID,
		Phase:        model.PhaseMounted,
		RevisionID:   revisionID,
		SessionID:    session.ID,
		StartedAt:    at.UTC(),
		UpdatedAt:    at.UTC(),
		Attributes:   map[string]string{"source": "operations-api"},
	}
	s.operations[operation.ID] = operation
	s.sessions[operation.ID] = session
	s.active = operation.ID
	return operation.Clone()
}

func (s *StateStore) Transition(operationID string, next model.RunPhase, at time.Time) (model.Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	operation, exists := s.operations[operationID]
	if !exists {
		return model.Operation{}, ErrOperationNotFound
	}
	if err := operation.Transition(next, at); err != nil {
		return model.Operation{}, err
	}
	if next == model.PhaseComplete && s.active == operationID {
		s.active = ""
	}
	return operation.Clone(), nil
}

func (s *StateStore) UpdateThrottle(operationID string, percent float64, at time.Time) (model.Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	operation, exists := s.operations[operationID]
	if !exists {
		return model.Operation{}, ErrOperationNotFound
	}
	operation.Throttle = percent
	operation.UpdatedAt = at.UTC()
	return operation.Clone(), nil
}

func (s *StateStore) MarkAbort(operationID string, generation uint64, at time.Time) (model.Operation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	operation, exists := s.operations[operationID]
	if !exists {
		return model.Operation{}, ErrOperationNotFound
	}
	operation.AbortGeneration = generation
	if operation.Phase != model.PhaseAborting && operation.Phase != model.PhaseCooling && operation.Phase != model.PhaseComplete {
		if err := operation.Transition(model.PhaseAborting, at); err != nil {
			return model.Operation{}, err
		}
	}
	operation.UpdatedAt = at.UTC()
	return operation.Clone(), nil
}

func (s *StateStore) Get(operationID string) (model.Operation, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	operation, exists := s.operations[operationID]
	if !exists {
		return model.Operation{}, false
	}
	return operation.Clone(), true
}

func (s *StateStore) List() []model.Operation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Operation, 0, len(s.operations))
	for _, operation := range s.operations {
		result = append(result, operation.Clone())
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].StartedAt.After(result[j].StartedAt)
	})
	return result
}

func (s *StateStore) Active() (model.Operation, engine.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	operation, exists := s.operations[s.active]
	if !exists {
		return model.Operation{}, engine.Session{}, false
	}
	return operation.Clone(), s.sessions[s.active], true
}

func (s *StateStore) CurrentPhase() model.RunPhase {
	operation, _, exists := s.Active()
	if !exists {
		return model.PhaseComplete
	}
	return operation.Phase
}
