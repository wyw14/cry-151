package stand

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type Requirement struct {
	EquipmentID string
	Kind        string
}

type Interlock struct {
	registry *Registry
	required []Requirement
	timeout  time.Duration
}

func NewInterlock(registry *Registry, required []Requirement, timeout time.Duration) *Interlock {
	return &Interlock{
		registry: registry,
		required: append([]Requirement(nil), required...),
		timeout:  timeout,
	}
}

func (i *Interlock) Evaluate(now time.Time) []model.InterlockStatus {
	snapshot := i.registry.Snapshot(now)
	statuses := make([]model.InterlockStatus, 0, len(i.required))
	for _, requirement := range i.required {
		device, exists := snapshot.Devices[requirement.EquipmentID]
		engaged := !exists || device.Kind != requirement.Kind || !model.EquipmentReadyForRun(device, now, i.timeout)
		reason := "ready"
		if !exists {
			reason = "equipment missing"
		} else if device.Kind != requirement.Kind {
			reason = fmt.Sprintf("expected kind %s", requirement.Kind)
		} else if device.State != model.EquipmentReady {
			reason = fmt.Sprintf("equipment state is %s", device.State)
		} else if now.Sub(device.LastHeartbeat) > i.timeout {
			reason = "heartbeat expired"
		}
		statuses = append(statuses, model.InterlockStatus{
			ID:        "equipment-" + requirement.EquipmentID,
			Name:      requirement.Kind + " ready",
			Engaged:   engaged,
			Reason:    reason,
			UpdatedAt: now.UTC(),
		})
	}
	return statuses
}

func (i *Interlock) Permit(now time.Time) error {
	for _, status := range i.Evaluate(now) {
		if status.Engaged {
			return fmt.Errorf("interlock %s engaged: %s", status.ID, status.Reason)
		}
	}
	return nil
}
