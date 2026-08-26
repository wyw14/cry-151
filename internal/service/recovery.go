package service

import (
	"errors"

	"github.com/wyw14/cry-151/internal/model"
)

func (r *Runtime) SaveActiveRecovery() (model.RecoverySnapshot, error) {
	operation, _, exists := r.states.Active()
	if !exists {
		return model.RecoverySnapshot{}, errors.New("no active operation to save")
	}
	snapshot, err := r.recovery.Save(operation.ID)
	if err != nil {
		return model.RecoverySnapshot{}, err
	}
	return snapshot.Clone(), nil
}

func (r *Runtime) LoadRecovery(operationID string) (model.RecoverySnapshot, error) {
	return r.recovery.Load(operationID)
}

func (r *Runtime) CaptureIndexes(operationID string) []model.CaptureIndex {
	return r.catalog.List(operationID)
}

func (r *Runtime) LimitDecisions() []model.LimitDecision {
	return r.limitLog.Recent()
}
