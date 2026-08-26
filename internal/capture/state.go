package capture

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

func (w *Writer) Finalize(parent context.Context, timeout time.Duration) error {
	if timeout <= 0 {
		return errors.New("capture finalization timeout must be positive")
	}
	base := context.WithoutCancel(parent)
	ctx, cancel := context.WithTimeout(base, timeout)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.closed {
			done <- nil
			return
		}
		err := w.flushAndSealLocked(time.Now())
		if err == nil {
			w.closed = true
		}
		done <- err
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *Writer) CurrentIndex() model.CaptureIndex {
	w.mu.Lock()
	defer w.mu.Unlock()
	return model.CaptureIndex{
		OperationID: w.operationID,
		Segment:     w.segment,
		First:       w.first,
		Last:        w.last,
		Bytes:       w.written,
	}
}
