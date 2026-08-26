package calibration

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type transientSource struct {
	mu    sync.Mutex
	calls int
}

func (s *transientSource) Load(context.Context) (model.Calibration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.calls == 1 {
		return model.Calibration{}, errors.New("temporary storage timeout")
	}
	return model.Calibration{RevisionID: "rev-7", EngineFamily: "TC", LoadedAt: time.Now().UTC(), ChannelScales: map[string]float64{"rpm": 1}}, nil
}

func TestTransientCalibrationLoadFailureIsRetryable(t *testing.T) {
	manager := NewManager(&transientSource{})
	if _, err := manager.Current(context.Background()); err == nil {
		t.Fatal("first transient load unexpectedly succeeded")
	}
	profile, err := manager.Current(context.Background())
	if err != nil {
		t.Fatalf("recovered source was not retried: %v", err)
	}
	if profile.RevisionID != "rev-7" || manager.Attempts() != 2 {
		t.Fatalf("unexpected recovered profile or attempts: %#v, %d", profile, manager.Attempts())
	}
}
