package limit

import (
	"context"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type PhaseSource interface {
	CurrentPhase() model.RunPhase
}

type AbortSink interface {
	RequestAbort(context.Context, string) error
}

type Integration struct {
	evaluator *Evaluator
	log       *DecisionLog
	phase     PhaseSource
	abort     AbortSink
	mu        sync.Mutex
	processed uint64
}

func NewIntegration(evaluator *Evaluator, log *DecisionLog, phase PhaseSource, abort AbortSink) *Integration {
	return &Integration{evaluator: evaluator, log: log, phase: phase, abort: abort}
}

func (i *Integration) Consume(ctx context.Context, frame model.TelemetryFrame) error {
	result := i.evaluator.Evaluate(i.phase.CurrentPhase(), frame, time.Now())
	decision := result.(*Decision).Model()
	i.log.Add(decision)
	i.mu.Lock()
	i.processed++
	i.mu.Unlock()
	if !result.Allowed() {
		return i.abort.RequestAbort(ctx, result.Explanation())
	}
	return nil
}

func (i *Integration) Processed() uint64 {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.processed
}
