package run

import (
	"context"
	"sync"

	"github.com/wyw14/cry-151/internal/model"
	"github.com/wyw14/cry-151/internal/telemetry"
)

type TelemetryIntegration struct {
	pipeline *telemetry.Pipeline
	mu       sync.Mutex
	last     model.TelemetryFrame
}

func NewTelemetryIntegration(pipeline *telemetry.Pipeline) *TelemetryIntegration {
	return &TelemetryIntegration{pipeline: pipeline}
}

func (i *TelemetryIntegration) Start(ctx context.Context) {
	i.pipeline.Start(ctx)
}

func (i *TelemetryIntegration) Ingest(ctx context.Context, payload []byte) (model.TelemetryFrame, error) {
	frame, err := i.pipeline.Ingest(ctx, payload)
	if err != nil || frame.Source == "" {
		return frame, err
	}
	i.mu.Lock()
	i.last = frame.Clone()
	i.mu.Unlock()
	return frame, nil
}

func (i *TelemetryIntegration) LastFrame() (model.TelemetryFrame, bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.last.Clone(), i.last.Source != ""
}

func (i *TelemetryIntegration) Counters() (uint64, uint64, uint64) {
	return i.pipeline.Counters()
}
