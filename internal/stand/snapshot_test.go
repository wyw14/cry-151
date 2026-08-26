package stand

import (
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
