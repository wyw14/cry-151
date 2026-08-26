package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wyw14/cry-151/internal/abort"
	"github.com/wyw14/cry-151/internal/calibration"
	"github.com/wyw14/cry-151/internal/capture"
	"github.com/wyw14/cry-151/internal/cooling"
	"github.com/wyw14/cry-151/internal/engine"
	"github.com/wyw14/cry-151/internal/journal"
	"github.com/wyw14/cry-151/internal/limit"
	"github.com/wyw14/cry-151/internal/model"
	runpkg "github.com/wyw14/cry-151/internal/run"
	"github.com/wyw14/cry-151/internal/stand"
	"github.com/wyw14/cry-151/internal/telemetry"
	"github.com/wyw14/cry-151/internal/throttle"
)

type Config struct {
	DataDirectory string
	StandID       string
	EngineFamily  string
}

type Runtime struct {
	mu             sync.RWMutex
	config         Config
	journal        *journal.Store
	journalFlow    *journal.Coordinator
	stand          *stand.Registry
	interlock      *stand.Interlock
	standFlow      *stand.Coordinator
	calibration    *calibration.Manager
	captures       *capture.Manager
	catalog        *journal.CaptureCatalog
	device         *engine.Device
	transport      *engine.CommandTransport
	history        *engine.CommandHistory
	sessions       *engine.SessionManager
	mailbox        *throttle.Mailbox
	executor       *throttle.Executor
	ramp           *throttle.Runner
	abort          *abort.Coordinator
	abortFlow      *abort.Integration
	abortReplay    *abort.Recovery
	latches        *abort.LatchStore
	states         *runpkg.StateStore
	runs           *runpkg.Coordinator
	lifecycle      *runpkg.Lifecycle
	cooling        *cooling.Integration
	limits         *limit.Integration
	limitEvaluator *limit.Evaluator
	limitLog       *limit.DecisionLog
	broker         *telemetry.Broker
	telemetry      *runpkg.TelemetryIntegration
	incidents      *IncidentStore
	recovery       *runpkg.RecoveryManager
	monitor        *stand.Monitor
	standUpdates   chan stand.Snapshot
	safety         *SafetyFanout
	captureRoot    string
	coolingWaits   atomic.Uint64
	started        bool
	cancel         context.CancelFunc
}

func Open(ctx context.Context, config Config) (*Runtime, error) {
	if config.DataDirectory == "" {
		return nil, errors.New("data directory is required")
	}
	if config.StandID == "" {
		config.StandID = "stand-alpha"
	}
	if config.EngineFamily == "" {
		config.EngineFamily = "TC-A"
	}
	if err := os.MkdirAll(config.DataDirectory, 0o755); err != nil {
		return nil, err
	}
	journalStore, err := journal.Open(filepath.Join(config.DataDirectory, "journal"), 500)
	if err != nil {
		return nil, err
	}
	calibrationPath := filepath.Join(config.DataDirectory, "calibration", "active.json")
	if err := calibration.EnsureDefault(calibrationPath, config.EngineFamily); err != nil {
		return nil, err
	}
	calibrationManager := calibration.NewManager(calibration.NewFileSource(calibrationPath))
	profile, err := calibrationManager.Current(ctx)
	if err != nil {
		return nil, err
	}
	standRegistry := stand.NewRegistry(config.StandID)
	now := time.Now().UTC()
	for _, item := range []struct{ id, kind string }{
		{"engine-link", "engine-interface"},
		{"throttle-drive", "throttle-actuator"},
		{"telemetry-rack", "telemetry-receiver"},
		{"cooling-loop", "cooling-system"},
	} {
		standRegistry.Register(item.id, item.kind, now)
		_, _ = standRegistry.Heartbeat(item.id, model.EquipmentReady, map[string]float64{"health": 1}, now)
	}
	requirements := []stand.Requirement{
		{EquipmentID: "engine-link", Kind: "engine-interface"},
		{EquipmentID: "throttle-drive", Kind: "throttle-actuator"},
		{EquipmentID: "telemetry-rack", Kind: "telemetry-receiver"},
		{EquipmentID: "cooling-loop", Kind: "cooling-system"},
	}
	interlock := stand.NewInterlock(standRegistry, requirements, 30*time.Second)
	standFlow := stand.NewCoordinator(standRegistry, interlock)
	catalog := journal.NewCaptureCatalog()
	journalFlow := journal.NewCoordinator(journalStore, catalog)
	captures := capture.NewManager(filepath.Join(config.DataDirectory, "captures"), catalog)
	device := engine.NewDevice("device-" + config.EngineFamily)
	transport := engine.NewCommandTransport(device, 2*time.Millisecond)
	history := engine.NewCommandHistory(500)
	mailbox := throttle.NewMailbox()
	executor := throttle.NewExecutor(mailbox, transport, history)
	ramp := throttle.NewRunner(mailbox)
	latches := abort.NewLatchStore()
	abortCoordinator := abort.NewCoordinator(mailbox, latches, journalStore)
	abortFlow := abort.NewIntegration(abortCoordinator, 12)
	abortReplay := abort.NewRecovery(transport)
	states := runpkg.NewStateStore()
	sessions := engine.NewSessionManager()
	runs := runpkg.NewCoordinator(states, interlock, calibrationManager, sessions, captures, mailbox, abortCoordinator, journalStore)
	coolingController := cooling.NewController(850, 180)
	coolingIntegration := cooling.NewIntegration(coolingController, cooling.NewHistory(500))
	lifecycle := runpkg.NewLifecycle(runs, coolingIntegration)
	limitEvaluator := limit.NewEvaluator(profile.LimitRules)
	limitLog := limit.NewDecisionLog(500)
	limitIntegration := limit.NewIntegration(limitEvaluator, limitLog, runs, abortCoordinator)
	broker := telemetry.NewBroker()
	safety := NewSafetyFanout(abortFlow, limitIntegration, coolingIntegration, broker)
	hub := telemetry.NewHub(safety, captures, 256)
	pipeline := telemetry.NewPipeline(telemetry.NewReceiver(2048), telemetry.NewReorderer(), hub)
	telemetryIntegration := runpkg.NewTelemetryIntegration(pipeline)
	incidents := NewIncidentStore()
	recovery := runpkg.NewRecoveryManager(states, standRegistry, catalog, journalStore)
	standUpdates := make(chan stand.Snapshot, 8)
	monitor := stand.NewMonitor(standRegistry, 5*time.Second, 30*time.Second)
	runtime := &Runtime{
		config:         config,
		journal:        journalStore,
		journalFlow:    journalFlow,
		stand:          standRegistry,
		interlock:      interlock,
		standFlow:      standFlow,
		calibration:    calibrationManager,
		captures:       captures,
		catalog:        catalog,
		device:         device,
		transport:      transport,
		history:        history,
		sessions:       sessions,
		mailbox:        mailbox,
		executor:       executor,
		ramp:           ramp,
		abort:          abortCoordinator,
		abortFlow:      abortFlow,
		abortReplay:    abortReplay,
		latches:        latches,
		states:         states,
		runs:           runs,
		lifecycle:      lifecycle,
		cooling:        coolingIntegration,
		limits:         limitIntegration,
		limitEvaluator: limitEvaluator,
		limitLog:       limitLog,
		broker:         broker,
		telemetry:      telemetryIntegration,
		incidents:      incidents,
		recovery:       recovery,
		monitor:        monitor,
		standUpdates:   standUpdates,
		safety:         safety,
		captureRoot:    filepath.Join(config.DataDirectory, "captures"),
	}
	abortCoordinator.SetObserver(runtime.observeAbort)
	return runtime, nil
}

func (r *Runtime) Start(parent context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.started {
		return
	}
	ctx, cancel := context.WithCancel(parent)
	r.cancel = cancel
	r.started = true
	go r.executor.Run(ctx)
	go r.monitor.Run(ctx, r.standUpdates)
	go r.consumeStandUpdates(ctx)
	go r.consumeCoolingWaits(ctx)
	r.telemetry.Start(ctx)
}

func (r *Runtime) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
	_ = r.captures.CloseAll(3 * time.Second)
	r.transport.Close()
	r.started = false
}

func (r *Runtime) observeAbort(latch abort.Latch) {
	_, _ = r.states.MarkAbort(latch.OperationID, latch.Generation, latch.LatchedAt)
	r.incidents.Open(latch.OperationID, "critical", "emergency-stop", latch.Reason, latch.LatchedAt)
}

func (r *Runtime) StartOperation(ctx context.Context, engineSerial string) (model.Operation, error) {
	return r.runs.Start(ctx, engineSerial)
}

func (r *Runtime) SetThrottle(ctx context.Context, operationID string, percent float64) (model.Operation, error) {
	return r.runs.SetThrottle(ctx, operationID, percent)
}

func (r *Runtime) ApplyThrottlePlan(ctx context.Context, operationID string, percents []float64, hold time.Duration) (model.Operation, error) {
	operation, session, exists := r.states.Active()
	if !exists || operation.ID != operationID {
		return model.Operation{}, runpkg.ErrOperationNotFound
	}
	steps := make([]throttle.Step, 0, len(percents))
	for _, percent := range percents {
		steps = append(steps, throttle.Step{Percent: percent, Hold: hold, MaxDelta: 100})
	}
	if err := r.ramp.Execute(ctx, operationID, session.WireID, steps); err != nil {
		return model.Operation{}, err
	}
	if len(percents) == 0 {
		return operation, nil
	}
	return r.states.UpdateThrottle(operationID, percents[len(percents)-1], time.Now())
}

func (r *Runtime) AbortOperation(ctx context.Context, operationID, reason string) (model.Operation, error) {
	operation, _, exists := r.states.Active()
	if !exists || operation.ID != operationID {
		return model.Operation{}, runpkg.ErrOperationNotFound
	}
	if err := r.abort.RequestAbort(ctx, reason); err != nil {
		return model.Operation{}, err
	}
	updated, _ := r.states.Get(operationID)
	return updated, nil
}

func (r *Runtime) StopOperation(ctx context.Context, operationID, reason string) (model.Operation, error) {
	return r.lifecycle.StopAndCool(ctx, operationID, reason)
}

func (r *Runtime) ConfirmAbort(ctx context.Context, operationID string) (bool, error) {
	latch, exists := r.latches.Get(operationID)
	if !exists {
		return false, runpkg.ErrOperationNotFound
	}
	return r.abortReplay.Confirm(ctx, latch), nil
}

func (r *Runtime) RefreshCalibration(ctx context.Context) (model.Calibration, error) {
	r.calibration.Invalidate("")
	profile, err := r.calibration.Current(ctx)
	if err != nil {
		return model.Calibration{}, err
	}
	r.limitEvaluator.ReplaceRules(profile.LimitRules)
	return profile, nil
}

func (r *Runtime) Operations() []model.Operation {
	return r.runs.Operations()
}

func (r *Runtime) Equipment() []model.Equipment {
	return r.standFlow.Equipment(time.Now())
}

func (r *Runtime) CaptureFrames(operationID string) ([]model.TelemetryFrame, error) {
	return capture.NewReader(filepath.Join(r.captureRoot, operationID)).Frames()
}

func (r *Runtime) Interlocks() []model.InterlockStatus {
	statuses := r.standFlow.Interlocks(time.Now())
	return append(statuses, r.latches.Interlocks()...)
}

func (r *Runtime) Incidents() []model.Incident {
	return r.incidents.List()
}

func (r *Runtime) ResolveIncident(incidentID string) bool {
	return r.incidents.Resolve(incidentID, time.Now())
}

func (r *Runtime) Ingest(ctx context.Context, payload []byte) (model.TelemetryFrame, error) {
	return r.telemetry.Ingest(ctx, payload)
}

func (r *Runtime) SubmitTelemetry(ctx context.Context, frame model.TelemetryFrame) (model.TelemetryFrame, error) {
	payload, err := telemetry.EncodeFrame(frame)
	if err != nil {
		return model.TelemetryFrame{}, err
	}
	return r.Ingest(ctx, payload)
}

func (r *Runtime) Subscribe(buffer int) (<-chan model.TelemetryFrame, func()) {
	return r.broker.Subscribe(buffer)
}

func (r *Runtime) Health() map[string]any {
	received, rejected, stale := r.telemetry.Counters()
	completed, failed := r.executor.Counters()
	events, _ := r.journalFlow.Replay("", 0)
	recentEvents := r.journalFlow.Recent(10)
	standSnapshot := r.stand.Snapshot(time.Now())
	readyEquipment := standSnapshot.ReadyCount(time.Now(), 30*time.Second)
	temperature, coolingThreshold, coolingSamples := r.cooling.Status()
	lastDecision, hasDecision := r.limitLog.Last()
	activeOperation, activeSession, hasActive := r.states.Active()
	activeDuration := time.Duration(0)
	activeCapture := false
	currentCapture := model.CaptureIndex{}
	activeSessionOpen := false
	abortLatched := false
	lastSealed := model.CaptureIndex{}
	hasSealed := false
	if hasActive {
		activeDuration = activeOperation.Duration(time.Now())
		activeCapture = r.captures.Active(activeOperation.ID)
		currentCapture, _ = r.captures.CurrentIndex(activeOperation.ID)
		_, activeSessionOpen = r.sessions.Snapshot(activeSession.ID)
		_, abortLatched = r.mailbox.Latched(activeOperation.ID)
		lastSealed, hasSealed = r.catalog.Last(activeOperation.ID)
	}
	serial, throttlePercent, _ := r.device.State()
	lastFrame, hasLastFrame := r.telemetry.LastFrame()
	return map[string]any{
		"status":                    "ok",
		"telemetry_received":        received,
		"telemetry_rejected":        rejected,
		"telemetry_stale":           stale,
		"commands_completed":        completed,
		"commands_failed":           failed,
		"stream_subscribers":        r.broker.SubscriberCount(),
		"safety_frames":             r.safety.Processed(),
		"limit_frames":              r.limits.Processed(),
		"abort_frames":              r.abortFlow.Requests(),
		"abort_generation":          r.abort.CurrentGeneration(),
		"abort_latched":             abortLatched,
		"event_count":               len(events),
		"recent_event_count":        len(recentEvents),
		"ready_equipment":           readyEquipment,
		"cooling_temperature":       temperature,
		"cooling_threshold":         coolingThreshold,
		"cooling_samples":           len(coolingSamples),
		"has_limit_decision":        hasDecision,
		"last_limit_decision":       lastDecision,
		"active_operation":          hasActive && activeOperation.Active(),
		"active_duration":           activeDuration.String(),
		"active_capture":            activeCapture,
		"capture_index":             currentCapture,
		"last_sealed_capture":       lastSealed,
		"has_sealed_capture":        hasSealed,
		"active_session":            activeSessionOpen,
		"device_serial":             serial,
		"device_throttle":           throttlePercent,
		"calibration_attempts":      r.calibration.Attempts(),
		"command_history":           len(r.history.Recent()),
		"cooling_wait_observations": r.coolingWaits.Load(),
		"has_last_telemetry":        hasLastFrame,
		"last_telemetry":            lastFrame,
	}
}

func (r *Runtime) consumeStandUpdates(ctx context.Context) {
	for {
		select {
		case <-r.standUpdates:
		case <-ctx.Done():
			return
		}
	}
}

func (r *Runtime) consumeCoolingWaits(ctx context.Context) {
	observations := r.cooling.WaitObservations()
	for {
		select {
		case <-observations:
			r.coolingWaits.Add(1)
		case <-ctx.Done():
			return
		}
	}
}
