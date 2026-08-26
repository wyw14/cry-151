package stand

import (
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

func TestSnapshotListsRegisteredEquipment(t *testing.T) {
	registry := NewRegistry("stand-test")
	now := time.Now().UTC()
	registry.Register("engine", "engine-interface", now)
	_, err := registry.Heartbeat("engine", model.EquipmentReady, map[string]float64{"health": 1}, now)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := registry.Snapshot(now)
	devices := snapshot.DeviceList()
	if len(devices) != 1 || devices[0].ID != "engine" || devices[0].State != model.EquipmentReady {
		t.Fatalf("unexpected equipment list: %#v", devices)
	}
}

// TestSnapshotConcurrentWithHeartbeat mirrors the reported "concurrent map read
// and map write" between run-enable (which evaluates interlocks via Snapshot)
// and the device heartbeat path (which writes the registry view). Run with
// -race to catch any future regression where Snapshot hands out the live view.
func TestSnapshotConcurrentWithHeartbeat(t *testing.T) {
	registry := NewRegistry("stand-rt")
	requirements := []Requirement{
		{EquipmentID: "engine-link", Kind: "engine-interface"},
		{EquipmentID: "throttle-drive", Kind: "throttle-actuator"},
	}
	interlock := NewInterlock(registry, requirements, 30*time.Second)
	now := time.Now().UTC()
	for _, req := range requirements {
		registry.Register(req.EquipmentID, req.Kind, now)
		_, _ = registry.Heartbeat(req.EquipmentID, model.EquipmentReady, map[string]float64{"health": 1}, now)
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})
	const goroutines = 8

	// Run-enable path: evaluate interlocks, which snapshot the registry.
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					_ = interlock.Evaluate(time.Now())
					_ = interlock.Permit(time.Now())
				}
			}
		}()
	}

	// Device-heartbeat path: write the registry view.
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					id := requirements[i%len(requirements)].EquipmentID
					_, _ = registry.Heartbeat(id, model.EquipmentReady, map[string]float64{"health": float64(i)}, time.Now())
				}
			}
		}(i)
	}

	time.Sleep(100 * time.Millisecond)
	close(stop)
	wg.Wait()
}
