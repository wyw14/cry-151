package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/wyw14/cry-151/internal/model"
)

func (s *Server) handleTelemetryStream(writer http.ResponseWriter, request *http.Request) {
	flusher, ok := writer.(http.Flusher)
	if !ok {
		writeError(writer, http.StatusNotImplemented, errors.New("streaming is unavailable"))
		return
	}
	frames, cancel := s.backend.Subscribe(64)
	defer cancel()
	writer.Header().Set("Content-Type", "text/event-stream")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.Header().Set("Connection", "keep-alive")
	writer.WriteHeader(http.StatusOK)
	flusher.Flush()
	err := s.streams.Serve(request.Context(), frames, func(frame model.TelemetryFrame) error {
		encoded, err := json.Marshal(frame)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(writer, "event: telemetry\ndata: %s\n\n", encoded); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	})
	if err != nil && !errors.Is(err, request.Context().Err()) {
		return
	}
}
