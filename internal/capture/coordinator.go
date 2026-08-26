package capture

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/journal"
	"github.com/wyw14/cry-151/internal/model"
)

var ErrWriterClosed = errors.New("capture writer closed")

type Writer struct {
	mu          sync.Mutex
	directory   string
	operationID string
	maxBytes    int64
	segment     int
	first       uint64
	last        uint64
	written     int64
	file        *os.File
	buffer      *bufio.Writer
	catalog     *journal.CaptureCatalog
	closed      bool
}

func OpenWriter(directory, operationID string, maxBytes int64, catalog *journal.CaptureCatalog) (*Writer, error) {
	if maxBytes < 256 {
		return nil, errors.New("capture segment size is too small")
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, err
	}
	w := &Writer{
		directory:   directory,
		operationID: operationID,
		maxBytes:    maxBytes,
		catalog:     catalog,
	}
	if err := w.openSegment(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Writer) Consume(ctx context.Context, frame model.TelemetryFrame) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	return w.WriteFrame(frame)
}

func (w *Writer) WriteFrame(frame model.TelemetryFrame) error {
	encoded, err := json.Marshal(frame)
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return ErrWriterClosed
	}
	if w.written > 0 && w.written+int64(len(encoded)) > w.maxBytes {
		if err := w.rotateLocked(time.Now()); err != nil {
			return err
		}
	}
	if _, err := w.buffer.Write(encoded); err != nil {
		return err
	}
	if w.first == 0 {
		w.first = frame.Extended
	}
	w.last = frame.Extended
	w.written += int64(len(encoded))
	return nil
}

func (w *Writer) rotateLocked(at time.Time) error {
	if err := w.flushAndSealLocked(at); err != nil {
		return err
	}
	w.segment++
	w.first = 0
	w.last = 0
	w.written = 0
	return w.openSegment()
}

func (w *Writer) flushAndSealLocked(at time.Time) error {
	// Flush buffered frames to the active file before closing it and renaming
	// it into its sealed segment path. Closing or renaming first strands the
	// tail frames still held in the bufio.Writer: the sealed file ends up
	// shorter than the in-memory index (w.first/w.last/w.written) claims, so
	// the catalog points at the next segment while the trailing records stay
	// in the old segment's buffer, surfacing as a segment offset mismatch on
	// recovery read-back. Flush -> sync -> close -> rename keeps the durable
	// bytes and the recorded index in agreement.
	if err := w.buffer.Flush(); err != nil {
		return err
	}
	if err := w.file.Sync(); err != nil {
		return err
	}
	if err := w.file.Close(); err != nil {
		return err
	}
	active := filepath.Join(w.directory, "capture.active")
	sealed := filepath.Join(w.directory, fmt.Sprintf("capture-%04d.ndjson", w.segment))
	if err := os.Rename(active, sealed); err != nil {
		return err
	}
	if w.written > 0 {
		w.catalog.Commit(model.CaptureIndex{
			OperationID: w.operationID,
			Segment:     w.segment,
			First:       w.first,
			Last:        w.last,
			Bytes:       w.written,
			SealedAt:    at.UTC(),
		})
	}
	return nil
}

func (w *Writer) openSegment() error {
	file, err := os.OpenFile(filepath.Join(w.directory, "capture.active"), os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	w.file = file
	w.buffer = bufio.NewWriterSize(file, 64*1024)
	return nil
}
