package stand

import (
	"context"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type Monitor struct {
	registry *Registry
	interval time.Duration
	timeout  time.Duration
}

func NewMonitor(registry *Registry, interval, timeout time.Duration) *Monitor {
	return &Monitor{registry: registry, interval: interval, timeout: timeout}
}

func (m *Monitor) Run(ctx context.Context, updates chan<- Snapshot) {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()
	for {
		select {
		case now := <-ticker.C:
			snapshot := m.registry.Snapshot(now)
			for id, device := range snapshot.Devices {
				if now.Sub(device.LastHeartbeat) <= m.timeout || device.State == model.EquipmentFaulted {
					continue
				}
				_, _ = m.registry.Heartbeat(id, model.EquipmentOffline, device.Metrics, now)
			}
			select {
			case updates <- m.registry.Snapshot(now):
			default:
			}
		case <-ctx.Done():
			return
		}
	}
}
