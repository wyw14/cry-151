package model

import "time"

type LimitRule struct {
	ID           string   `json:"id"`
	Metric       string   `json:"metric"`
	Maximum      float64  `json:"maximum"`
	MinimumPhase RunPhase `json:"minimum_phase"`
}

type LimitDecision struct {
	Permitted bool      `json:"permitted"`
	RuleID    string    `json:"rule_id,omitempty"`
	Reason    string    `json:"reason"`
	At        time.Time `json:"at"`
}

type InterlockStatus struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Engaged   bool      `json:"engaged"`
	Reason    string    `json:"reason"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Incident struct {
	ID          string     `json:"id"`
	OperationID string     `json:"operation_id"`
	Severity    string     `json:"severity"`
	Kind        string     `json:"kind"`
	Message     string     `json:"message"`
	OccurredAt  time.Time  `json:"occurred_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}
