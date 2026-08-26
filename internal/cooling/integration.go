package cooling

import (
	"context"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type Integration struct {
	controller *Controller
	history    *History
}

func NewIntegration(controller *Controller, history *History) *Integration {
	return &Integration{controller: controller, history: history}
}

func (i *Integration) Consume(ctx context.Context, frame model.TelemetryFrame) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	revision := i.controller.Update(frame.Temperature)
	i.history.Add(Sample{Temperature: frame.Temperature, At: time.Now().UTC(), Revision: revision})
	return nil
}

func (i *Integration) Wait(ctx context.Context) error {
	return i.controller.WaitUntilCool(ctx)
}

func (i *Integration) Status() (float64, float64, []Sample) {
	temperature, threshold, _ := i.controller.State()
	return temperature, threshold, i.history.Samples()
}

func (i *Integration) WaitObservations() <-chan uint64 {
	return i.controller.WaitObservations()
}
