package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-151/internal/model"
)

func (s *Server) handleEquipment(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.backend.Equipment())
}

func (s *Server) handleInterlocks(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.backend.Interlocks())
}

func (s *Server) handleIncidents(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.backend.Incidents())
}

func (s *Server) handleResolveIncident(writer http.ResponseWriter, request *http.Request) {
	resolved := s.backend.ResolveIncident(chi.URLParam(request, "incidentID"))
	if !resolved {
		writeError(writer, http.StatusNotFound, errors.New("incident not found or already resolved"))
		return
	}
	writeJSON(writer, http.StatusOK, map[string]bool{"resolved": true})
}

func (s *Server) handleCaptures(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.backend.CaptureIndexes(chi.URLParam(request, "operationID")))
}

func (s *Server) handleLimits(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.backend.LimitDecisions())
}

func (s *Server) handleCaptureFrames(writer http.ResponseWriter, request *http.Request) {
	frames, err := s.backend.CaptureFrames(chi.URLParam(request, "operationID"))
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, frames)
}

func (s *Server) handleSaveRecovery(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := s.backend.SaveActiveRecovery()
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, snapshot)
}

func (s *Server) handleLoadRecovery(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := s.backend.LoadRecovery(chi.URLParam(request, "operationID"))
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, snapshot)
}

func (s *Server) handleCalibrationReload(writer http.ResponseWriter, request *http.Request) {
	profile, err := s.backend.RefreshCalibration(request.Context())
	if err != nil {
		writeError(writer, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(writer, http.StatusOK, profile)
}

func (s *Server) handleStreamStats(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.StreamStats())
}

func (s *Server) handleTelemetry(writer http.ResponseWriter, request *http.Request) {
	var frame model.TelemetryFrame
	if err := decodeJSON(request, &frame); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if frame.ReceivedAt.IsZero() {
		frame.ReceivedAt = time.Now().UTC()
	}
	accepted, err := s.backend.SubmitTelemetry(request.Context(), frame)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, accepted)
}
