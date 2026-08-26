package model

import (
	"fmt"
	"time"
)

type Operation struct {
	ID              string            `json:"id"`
	EngineSerial    string            `json:"engine_serial"`
	StandID         string            `json:"stand_id"`
	Phase           RunPhase          `json:"phase"`
	RevisionID      string            `json:"revision_id"`
	SessionID       string            `json:"session_id"`
	Throttle        float64           `json:"throttle"`
	AbortGeneration uint64            `json:"abort_generation"`
	StartedAt       time.Time         `json:"started_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
	CompletedAt     *time.Time        `json:"completed_at,omitempty"`
	Attributes      map[string]string `json:"attributes"`
}

func (o Operation) Clone() Operation {
	clone := o
	clone.Attributes = make(map[string]string, len(o.Attributes))
	for key, value := range o.Attributes {
		clone.Attributes[key] = value
	}
	if o.CompletedAt != nil {
		completed := *o.CompletedAt
		clone.CompletedAt = &completed
	}
	return clone
}

func (o *Operation) Transition(next RunPhase, at time.Time) error {
	if !o.Phase.CanTransition(next) {
		return fmt.Errorf("operation %s cannot transition from %s to %s", o.ID, o.Phase, next)
	}
	o.Phase = next
	o.UpdatedAt = at.UTC()
	if next == PhaseComplete {
		completed := at.UTC()
		o.CompletedAt = &completed
	}
	return nil
}

func (o Operation) Active() bool {
	return o.Phase != PhaseComplete
}

func (o Operation) Duration(now time.Time) time.Duration {
	if o.CompletedAt != nil {
		return o.CompletedAt.Sub(o.StartedAt)
	}
	return now.Sub(o.StartedAt)
}
