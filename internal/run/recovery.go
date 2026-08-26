package run

import (
	"time"

	"github.com/wyw14/cry-151/internal/journal"
	"github.com/wyw14/cry-151/internal/model"
	"github.com/wyw14/cry-151/internal/stand"
)

type RecoveryManager struct {
	states   *StateStore
	stand    *stand.Registry
	captures *journal.CaptureCatalog
	events   *journal.Store
}

func NewRecoveryManager(states *StateStore, standRegistry *stand.Registry, captures *journal.CaptureCatalog, events *journal.Store) *RecoveryManager {
	return &RecoveryManager{states: states, stand: standRegistry, captures: captures, events: events}
}

func (m *RecoveryManager) Save(operationID string) (model.RecoverySnapshot, error) {
	operation, exists := m.states.Get(operationID)
	if !exists {
		return model.RecoverySnapshot{}, ErrOperationNotFound
	}
	standSnapshot := m.stand.Snapshot(time.Now())
	snapshot := model.RecoverySnapshot{
		Operation:      operation,
		Equipment:      standSnapshot.Devices,
		CaptureIndexes: m.captures.List(operationID),
		LastEvent:      m.events.Sequence(),
		SavedAt:        time.Now().UTC(),
	}
	if err := snapshot.Validate(); err != nil {
		return model.RecoverySnapshot{}, err
	}
	if err := m.events.SaveSnapshot("operation-"+operationID, snapshot); err != nil {
		return model.RecoverySnapshot{}, err
	}
	return snapshot.Clone(), nil
}

func (m *RecoveryManager) Load(operationID string) (model.RecoverySnapshot, error) {
	var snapshot model.RecoverySnapshot
	if err := m.events.LoadSnapshot("operation-"+operationID, &snapshot); err != nil {
		return model.RecoverySnapshot{}, err
	}
	if err := snapshot.Validate(); err != nil {
		return model.RecoverySnapshot{}, err
	}
	return snapshot.Clone(), nil
}
