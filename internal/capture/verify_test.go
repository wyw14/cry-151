package capture

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/journal"
	"github.com/wyw14/cry-151/internal/model"
)

func TestRunCancellationStillAllowsBoundedCaptureFinalization(t *testing.T) {
	writer, err := OpenWriter(t.TempDir(), "run-8", 512, journal.NewCaptureCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteFrame(model.TelemetryFrame{Source: "rack", Extended: 1, ReceivedAt: time.Now().UTC(), RPM: 1000, Temperature: 200, Pressure: 12}); err != nil {
		t.Fatal(err)
	}
	parent, cancel := context.WithCancel(context.Background())
	cancel()
	writer.mu.Lock()
	result := make(chan error, 1)
	go func() {
		result <- writer.Finalize(parent, time.Second)
	}()
	time.Sleep(25 * time.Millisecond)
	writer.mu.Unlock()
	if err := <-result; err != nil {
		t.Fatalf("bounded finalization inherited cancellation: %v", err)
	}
	frames, err := NewReader(writer.directory).Frames()
	if err != nil || len(frames) != 1 {
		t.Fatalf("final capture was not readable: %d, %v", len(frames), err)
	}
}
