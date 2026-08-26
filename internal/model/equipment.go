package model

import "time"

type EquipmentState string

const (
	EquipmentOffline EquipmentState = "offline"
	EquipmentReady   EquipmentState = "ready"
	EquipmentRunning EquipmentState = "running"
	EquipmentFaulted EquipmentState = "faulted"
)

type Equipment struct {
	ID            string             `json:"id"`
	Kind          string             `json:"kind"`
	State         EquipmentState     `json:"state"`
	LastHeartbeat time.Time          `json:"last_heartbeat"`
	Revision      uint64             `json:"revision"`
	Metrics       map[string]float64 `json:"metrics"`
}

func (e Equipment) Clone() Equipment {
	clone := e
	clone.Metrics = make(map[string]float64, len(e.Metrics))
	for key, value := range e.Metrics {
		clone.Metrics[key] = value
	}
	return clone
}

func EquipmentReadyForRun(e Equipment, now time.Time, timeout time.Duration) bool {
	return e.State == EquipmentReady && now.Sub(e.LastHeartbeat) <= timeout
}
