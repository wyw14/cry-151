package api

import (
	"context"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type Backend interface {
	Health() map[string]any
	Operations() []model.Operation
	Equipment() []model.Equipment
	Interlocks() []model.InterlockStatus
	Incidents() []model.Incident
	ResolveIncident(string) bool
	StartOperation(context.Context, string) (model.Operation, error)
	SetThrottle(context.Context, string, float64) (model.Operation, error)
	ApplyThrottlePlan(context.Context, string, []float64, time.Duration) (model.Operation, error)
	AbortOperation(context.Context, string, string) (model.Operation, error)
	StopOperation(context.Context, string, string) (model.Operation, error)
	ConfirmAbort(context.Context, string) (bool, error)
	RefreshCalibration(context.Context) (model.Calibration, error)
	SubmitTelemetry(context.Context, model.TelemetryFrame) (model.TelemetryFrame, error)
	CaptureIndexes(string) []model.CaptureIndex
	CaptureFrames(string) ([]model.TelemetryFrame, error)
	LimitDecisions() []model.LimitDecision
	SaveActiveRecovery() (model.RecoverySnapshot, error)
	LoadRecovery(string) (model.RecoverySnapshot, error)
	Subscribe(int) (<-chan model.TelemetryFrame, func())
}

type Server struct {
	backend Backend
	streams *StreamCoordinator
	webRoot string
}

func NewServer(backend Backend, webRoot string) *Server {
	return &Server{
		backend: backend,
		streams: NewStreamCoordinator(20 * time.Second),
		webRoot: webRoot,
	}
}
