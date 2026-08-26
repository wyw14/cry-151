package capture

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/journal"
	"github.com/wyw14/cry-151/internal/model"
)

func TestCaptureRotationFlushesBeforeSegmentSeal(t *testing.T) {
	directory := t.TempDir()
	writer, err := OpenWriter(directory, "run-4", 256, journal.NewCaptureCatalog())
	if err != nil {
		t.Fatal(err)
	}
	first := model.TelemetryFrame{Source: "rack", Sequence: 1, Extended: 1, ReceivedAt: time.Now().UTC(), RPM: 4100, Temperature: 600, Vibration: 2, Pressure: 33, Channels: map[string]float64{"rpm": 4100, "temperature": 600}}
	second := first.Clone()
	second.Sequence = 2
	second.Extended = 2
	second.Channels["probe-a"] = 1
	second.Channels["probe-b"] = 2
	if err := writer.WriteFrame(first); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteFrame(second); err != nil {
		t.Fatalf("rotation failed: %v", err)
	}
	if err := writer.Finalize(context.Background(), time.Second); err != nil {
		t.Fatal(err)
	}
	frames, err := NewReader(directory).Frames()
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 2 || frames[0].Extended != 1 || frames[1].Extended != 2 {
		t.Fatalf("unexpected sealed frames: %#v", frames)
	}
}
