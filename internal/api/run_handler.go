package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-151/internal/model"
)

type startOperationRequest struct {
	EngineSerial string `json:"engine_serial"`
}

type throttleRequest struct {
	Percent float64 `json:"percent"`
}

type throttlePlanRequest struct {
	Percents         []float64 `json:"percents"`
	HoldMilliseconds int       `json:"hold_milliseconds"`
}

type stopRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) handleOperations(writer http.ResponseWriter, request *http.Request) {
	operations := s.backend.Operations()
	phaseValue := request.URL.Query().Get("phase")
	if phaseValue == "" {
		writeJSON(writer, http.StatusOK, operations)
		return
	}
	phase, err := model.ParseRunPhase(phaseValue)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	filtered := make([]model.Operation, 0)
	for _, operation := range operations {
		if operation.Phase == phase {
			filtered = append(filtered, operation)
		}
	}
	writeJSON(writer, http.StatusOK, filtered)
}

func (s *Server) handleStartOperation(writer http.ResponseWriter, request *http.Request) {
	var input startOperationRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	input.EngineSerial = strings.TrimSpace(input.EngineSerial)
	if input.EngineSerial == "" {
		writeError(writer, http.StatusBadRequest, errors.New("engine_serial is required"))
		return
	}
	operation, err := s.backend.StartOperation(request.Context(), input.EngineSerial)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, operation)
}

func (s *Server) handleSetThrottle(writer http.ResponseWriter, request *http.Request) {
	var input throttleRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	operation, err := s.backend.SetThrottle(request.Context(), chi.URLParam(request, "operationID"), input.Percent)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, operation)
}

func (s *Server) handleThrottlePlan(writer http.ResponseWriter, request *http.Request) {
	var input throttlePlanRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	operation, err := s.backend.ApplyThrottlePlan(
		request.Context(),
		chi.URLParam(request, "operationID"),
		input.Percents,
		time.Duration(input.HoldMilliseconds)*time.Millisecond,
	)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, operation)
}

func (s *Server) handleAbort(writer http.ResponseWriter, request *http.Request) {
	var input stopRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	operation, err := s.backend.AbortOperation(request.Context(), chi.URLParam(request, "operationID"), input.Reason)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, operation)
}

func (s *Server) handleConfirmAbort(writer http.ResponseWriter, request *http.Request) {
	confirmed, err := s.backend.ConfirmAbort(request.Context(), chi.URLParam(request, "operationID"))
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]bool{"confirmed": confirmed})
}

func (s *Server) handleStop(writer http.ResponseWriter, request *http.Request) {
	var input stopRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	operation, err := s.backend.StopOperation(request.Context(), chi.URLParam(request, "operationID"), input.Reason)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, operation)
}
