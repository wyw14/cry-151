package stand

import (
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

func TestStandSnapshotsDoNotCopyMutexAroundSharedDeviceMap(t *testing.T) {
	registry := NewRegistry("stand-race")
	now := time.Now().UTC()
	registry.Register("engine", "engine-interface", now)
	_, err := registry.Heartbeat("engine", model.EquipmentReady, map[string]float64{"health": 1}, now)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := registry.Snapshot(now)
	start := make(chan struct{})
	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		<-start
		for index := 0; index < 4000; index++ {
			state := model.EquipmentReady
			if index%3 == 0 {
				state = model.EquipmentRunning
			}
			_, _ = registry.Heartbeat("engine", state, map[string]float64{"health": float64(index)}, now.Add(time.Duration(index)*time.Microsecond))
			runtime.Gosched()
		}
	}()
	go func() {
		defer wait.Done()
		<-start
		for index := 0; index < 4000; index++ {
			devices := snapshot.DeviceList()
			if len(devices) != 1 {
				t.Errorf("snapshot lost equipment: %d", len(devices))
				return
			}
			runtime.Gosched()
		}
	}()
	close(start)
	wait.Wait()
}
