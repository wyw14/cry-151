package run

import (
	"context"
	"time"

	"github.com/wyw14/cry-151/internal/cooling"
	"github.com/wyw14/cry-151/internal/model"
)

type Lifecycle struct {
	coordinator *Coordinator
	cooling     *cooling.Integration
}

func NewLifecycle(coordinator *Coordinator, coolingIntegration *cooling.Integration) *Lifecycle {
	return &Lifecycle{coordinator: coordinator, cooling: coolingIntegration}
}

func (l *Lifecycle) StopAndCool(ctx context.Context, operationID, reason string) (model.Operation, error) {
	operation, err := l.coordinator.Stop(ctx, operationID, reason)
	if err != nil {
		return model.Operation{}, err
	}
	coolingContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := l.cooling.Wait(coolingContext); err != nil {
		return operation, err
	}
	return l.coordinator.Complete(operationID)
}
