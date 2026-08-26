package api

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) Router() http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))
	router.Get("/healthz", s.handleHealth)
	router.Route("/api", func(api chi.Router) {
		api.Get("/operations", s.handleOperations)
		api.Post("/operations", s.handleStartOperation)
		api.Post("/operations/{operationID}/throttle", s.handleSetThrottle)
		api.Post("/operations/{operationID}/ramp", s.handleThrottlePlan)
		api.Post("/operations/{operationID}/abort", s.handleAbort)
		api.Post("/operations/{operationID}/abort/confirm", s.handleConfirmAbort)
		api.Post("/operations/{operationID}/stop", s.handleStop)
		api.Get("/operations/{operationID}/captures", s.handleCaptures)
		api.Get("/operations/{operationID}/frames", s.handleCaptureFrames)
		api.Post("/operations/recovery", s.handleSaveRecovery)
		api.Get("/operations/{operationID}/recovery", s.handleLoadRecovery)
		api.Get("/equipment", s.handleEquipment)
		api.Get("/interlocks", s.handleInterlocks)
		api.Get("/incidents", s.handleIncidents)
		api.Post("/incidents/{incidentID}/resolve", s.handleResolveIncident)
		api.Get("/limits", s.handleLimits)
		api.Get("/telemetry/stream", s.handleTelemetryStream)
		api.Post("/telemetry", s.handleTelemetry)
		api.Get("/telemetry/stats", s.handleStreamStats)
		api.Post("/calibration/reload", s.handleCalibrationReload)
	})
	files := http.FileServer(http.Dir(filepath.Clean(s.webRoot)))
	router.Handle("/web/*", http.StripPrefix("/web/", files))
	router.Get("/", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, "/web/operations.html", http.StatusTemporaryRedirect)
	})
	return router
}

func (s *Server) handleHealth(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.backend.Health())
}
