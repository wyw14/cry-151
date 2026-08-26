package model

import (
	"encoding/json"
	"time"
)

type Event struct {
	ID          string          `json:"id"`
	Sequence    uint64          `json:"sequence"`
	OperationID string          `json:"operation_id"`
	Kind        string          `json:"kind"`
	OccurredAt  time.Time       `json:"occurred_at"`
	Payload     json.RawMessage `json:"payload"`
}

func NewEventPayload(value any) (json.RawMessage, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(encoded), nil
}

type CaptureIndex struct {
	OperationID string    `json:"operation_id"`
	Segment     int       `json:"segment"`
	First       uint64    `json:"first"`
	Last        uint64    `json:"last"`
	Bytes       int64     `json:"bytes"`
	SealedAt    time.Time `json:"sealed_at"`
}

type Calibration struct {
	RevisionID    string             `json:"revision_id"`
	EngineFamily  string             `json:"engine_family"`
	LoadedAt      time.Time          `json:"loaded_at"`
	LimitRules    []LimitRule        `json:"limit_rules"`
	ChannelScales map[string]float64 `json:"channel_scales"`
}

func (c Calibration) Clone() Calibration {
	clone := c
	clone.LimitRules = append([]LimitRule(nil), c.LimitRules...)
	clone.ChannelScales = make(map[string]float64, len(c.ChannelScales))
	for key, value := range c.ChannelScales {
		clone.ChannelScales[key] = value
	}
	return clone
}
