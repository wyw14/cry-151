package limit

import (
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

func TestNoApplicableLimitDoesNotBecomeCallableNilResult(t *testing.T) {
	evaluator := NewEvaluator(nil)
	result := evaluator.Evaluate(model.PhaseIdle, model.TelemetryFrame{Channels: map[string]float64{}}, time.Now())
	if result == nil {
		t.Fatal("no-rule evaluation returned an absent result interface")
	}
	if !result.Allowed() || result.Explanation() == "" {
		t.Fatalf("unexpected neutral result: %v, %q", result.Allowed(), result.Explanation())
	}
}
