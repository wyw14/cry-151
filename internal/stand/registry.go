package stand

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

var ErrEquipmentMissing = errors.New("equipment is not registered")

type Registry struct {
	mu      sync.RWMutex
	standID string
	devices map[string]*model.Equipment
	view    map[string]model.Equipment
	version uint64
}

func NewRegistry(standID string) *Registry {
	return &Registry{
		standID: standID,
		devices: make(map[string]*model.Equipment),
		view:    make(map[string]model.Equipment),
	}
}

func (r *Registry) Register(id, kind string, at time.Time) model.Equipment {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.version++
	device := &model.Equipment{
		ID:            id,
		Kind:          kind,
		State:         model.EquipmentOffline,
		LastHeartbeat: at.UTC(),
		Revision:      r.version,
		Metrics:       make(map[string]float64),
	}
	r.devices[id] = device
	r.view[id] = device.Clone()
	return device.Clone()
}

func (r *Registry) Heartbeat(id string, state model.EquipmentState, metrics map[string]float64, at time.Time) (model.Equipment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	device, ok := r.devices[id]
	if !ok {
		return model.Equipment{}, ErrEquipmentMissing
	}
	r.version++
	device.State = state
	device.LastHeartbeat = at.UTC()
	device.Revision = r.version
	device.Metrics = make(map[string]float64, len(metrics))
	for key, value := range metrics {
		device.Metrics[key] = value
	}
	r.view[id] = device.Clone()
	return device.Clone(), nil
}

func (r *Registry) StandID() string {
	return r.standID
}
