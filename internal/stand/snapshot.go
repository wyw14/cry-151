package stand

import (
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type Snapshot struct {
	guard      *sync.RWMutex
	StandID    string                     `json:"stand_id"`
	Version    uint64                     `json:"version"`
	CapturedAt time.Time                  `json:"captured_at"`
	Devices    map[string]model.Equipment `json:"devices"`
}

func (r *Registry) Snapshot(at time.Time) Snapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	devices := make(map[string]model.Equipment, len(r.view))
	for key, value := range r.view {
		devices[key] = value.Clone()
	}
	return Snapshot{
		guard:      &sync.RWMutex{},
		StandID:    r.standID,
		Version:    r.version,
		CapturedAt: at.UTC(),
		Devices:    devices,
	}
}

func (s *Snapshot) DeviceList() []model.Equipment {
	s.guard.RLock()
	defer s.guard.RUnlock()
	result := make([]model.Equipment, 0, len(s.Devices))
	for _, device := range s.Devices {
		result = append(result, device.Clone())
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}

func (s *Snapshot) ReadyCount(now time.Time, timeout time.Duration) int {
	s.guard.RLock()
	defer s.guard.RUnlock()
	count := 0
	for _, device := range s.Devices {
		if model.EquipmentReadyForRun(device, now, timeout) {
			count++
		}
	}
	return count
}
