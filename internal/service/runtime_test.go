package service

import (
	"context"
	"testing"
)

func TestRuntimeStartsOperationAndReportsHealth(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runtime, err := Open(ctx, Config{DataDirectory: t.TempDir(), StandID: "stand-test", EngineFamily: "TC-T"})
	if err != nil {
		t.Fatal(err)
	}
	runtime.Start(ctx)
	defer runtime.Close()
	operation, err := runtime.StartOperation(ctx, "TC-T-001")
	if err != nil {
		t.Fatal(err)
	}
	if operation.ID == "" || operation.Phase != "idle" {
		t.Fatalf("unexpected operation: %#v", operation)
	}
	health := runtime.Health()
	if health["status"] != "ok" || health["active_operation"] != true {
		t.Fatalf("unexpected health: %#v", health)
	}
}
