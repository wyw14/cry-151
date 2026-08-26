package model

import (
	"errors"
	"time"
)

var ErrInvalidRecoverySnapshot = errors.New("invalid recovery snapshot")

type RecoverySnapshot struct {
	Operation      Operation            `json:"operation"`
	Equipment      map[string]Equipment `json:"equipment"`
	CaptureIndexes []CaptureIndex       `json:"capture_indexes"`
	Interlocks     []InterlockStatus    `json:"interlocks"`
	LastEvent      uint64               `json:"last_event"`
	SavedAt        time.Time            `json:"saved_at"`
}

func (s RecoverySnapshot) Validate() error {
	if s.Operation.ID == "" || s.Operation.StandID == "" || s.SavedAt.IsZero() {
		return ErrInvalidRecoverySnapshot
	}
	for _, index := range s.CaptureIndexes {
		if index.OperationID != s.Operation.ID || index.Last < index.First {
			return ErrInvalidRecoverySnapshot
		}
	}
	return nil
}

func (s RecoverySnapshot) Clone() RecoverySnapshot {
	clone := s
	clone.Operation = s.Operation.Clone()
	clone.Equipment = make(map[string]Equipment, len(s.Equipment))
	for key, value := range s.Equipment {
		clone.Equipment[key] = value.Clone()
	}
	clone.CaptureIndexes = append([]CaptureIndex(nil), s.CaptureIndexes...)
	clone.Interlocks = append([]InterlockStatus(nil), s.Interlocks...)
	return clone
}
