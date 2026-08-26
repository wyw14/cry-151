package capture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/journal"
	"github.com/wyw14/cry-151/internal/model"
)

// makeFrame builds a telemetry frame whose Extended sequence is set so that
// the capture reader's monotonicity check holds across all segments.
func makeFrame(extended uint64) model.TelemetryFrame {
	return model.TelemetryFrame{
		Source:      "rack-a",
		Sequence:    uint16(extended),
		Extended:    extended,
		ReceivedAt:  time.Unix(int64(extended+1), 0).UTC(),
		RPM:         2400,
		Temperature: 510,
		Vibration:   2.5,
		Pressure:    34,
	}
}

// indexFor returns the catalog entry for a segment, or fails the test if absent.
func indexFor(t *testing.T, catalog *journal.CaptureCatalog, operationID string, segment int) model.CaptureIndex {
	t.Helper()
	for _, index := range catalog.List(operationID) {
		if index.Segment == segment {
			return index
		}
	}
	t.Fatalf("catalog has no index for segment %d", segment)
	return model.CaptureIndex{}
}

// segmentFrames re-reads a sealed segment file from disk the same way the
// recovery reader does, so the test asserts what recovery actually observes.
func segmentFrames(t *testing.T, directory string, segment int) []model.TelemetryFrame {
	t.Helper()
	path := filepath.Join(directory, fmt.Sprintf("capture-%04d.ndjson", segment))
	frames, err := readSegment(path)
	if err != nil {
		t.Fatalf("readSegment segment %d: %v", segment, err)
	}
	return frames
}

// TestRotationFlushesTailBeforeSeal drives enough frames across a rotation to
// guarantee the bufio.Writer holds unwritten bytes when the segment is sealed.
// Before the fix, the tail frames stayed in the buffer, the sealed file was
// short, and the catalog index disagreed with the bytes on disk — a segment
// offset mismatch on restart read-back.
func TestRotationFlushesTailBeforeSeal(t *testing.T) {
	directory := t.TempDir()
	operationID := "op-rotation"
	catalog := journal.NewCaptureCatalog()

	// A segment size that forces rotation after only a handful of frames, and
	// stays well below the 64KB bufio buffer so the tail is still buffered when
	// rotation fires.
	writer, err := OpenWriter(directory, operationID, 600, catalog)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	const frameCount = 40
	for i := uint64(1); i <= frameCount; i++ {
		if err := writer.Consume(ctx, makeFrame(i)); err != nil {
			t.Fatalf("consume frame %d: %v", i, err)
		}
	}
	if err := writer.Finalize(context.Background(), 3*time.Second); err != nil {
		t.Fatalf("finalize: %v", err)
	}

	// The active file must be sealed as the final segment.
	if _, err := os.Stat(filepath.Join(directory, "capture.active")); err == nil {
		t.Fatalf("capture.active should have been sealed away")
	}

	// Every catalog index must match the frames actually on disk.
	indexes := catalog.List(operationID)
	if len(indexes) == 0 {
		t.Fatalf("expected at least one sealed segment index")
	}
	var lastExtended uint64
	for _, index := range indexes {
		frames := segmentFrames(t, directory, index.Segment)
		if len(frames) == 0 {
			t.Fatalf("segment %d has no frames on disk", index.Segment)
		}
		if frames[0].Extended != index.First {
			t.Fatalf("segment %d first frame mismatch: index=%d disk=%d",
				index.Segment, index.First, frames[0].Extended)
		}
		if frames[len(frames)-1].Extended != index.Last {
			t.Fatalf("segment %d last frame mismatch: index=%d disk=%d (tail frames stranded in buffer)",
				index.Segment, index.Last, frames[len(frames)-1].Extended)
		}
		if index.First <= lastExtended {
			t.Fatalf("segment %d starts at %d but previous segment ended at %d",
				index.Segment, index.First, lastExtended)
		}
		lastExtended = index.Last
	}
	if lastExtended != frameCount {
		t.Fatalf("sealed segments end at %d, expected %d", lastExtended, frameCount)
	}

	// And the union of all on-disk segments must reconstruct the full, ordered
	// capture with no gaps or duplicates — exactly what the recovery reader
	// checks on restart.
	all, err := NewReader(directory).Frames()
	if err != nil {
		t.Fatalf("read all frames: %v", err)
	}
	if len(all) != frameCount {
		t.Fatalf("frame count on disk = %d, want %d", len(all), frameCount)
	}
	for i, frame := range all {
		if frame.Extended != uint64(i+1) {
			t.Fatalf("frame %d extended = %d, want %d", i, frame.Extended, i+1)
		}
	}
}

// TestFinalizeFlushesActiveSegment ensures the final partial segment — which
// never rotates — is also flushed to disk and recorded, not stranded in the
// bufio buffer at shutdown.
func TestFinalizeFlushesActiveSegment(t *testing.T) {
	directory := t.TempDir()
	operationID := "op-finalize"
	catalog := journal.NewCaptureCatalog()

	writer, err := OpenWriter(directory, operationID, 1<<20, catalog)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	const frameCount = 25
	for i := uint64(1); i <= frameCount; i++ {
		if err := writer.Consume(ctx, makeFrame(i)); err != nil {
			t.Fatalf("consume frame %d: %v", i, err)
		}
	}
	if err := writer.Finalize(context.Background(), 3*time.Second); err != nil {
		t.Fatalf("finalize: %v", err)
	}

	index := indexFor(t, catalog, operationID, 0)
	frames := segmentFrames(t, directory, 0)
	if len(frames) != frameCount {
		t.Fatalf("segment 0 has %d frames on disk, want %d (tail stranded in buffer)",
			len(frames), frameCount)
	}
	if frames[len(frames)-1].Extended != index.Last {
		t.Fatalf("segment 0 last frame mismatch: index=%d disk=%d",
			index.Last, frames[len(frames)-1].Extended)
	}
}

// TestFinalizeIdempotent ensures closing twice does not error or double-seal.
func TestFinalizeIdempotent(t *testing.T) {
	directory := t.TempDir()
	operationID := "op-idem"
	catalog := journal.NewCaptureCatalog()

	writer, err := OpenWriter(directory, operationID, 1<<20, catalog)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Consume(context.Background(), makeFrame(1)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Finalize(context.Background(), 3*time.Second); err != nil {
		t.Fatalf("first finalize: %v", err)
	}
	if err := writer.Finalize(context.Background(), 3*time.Second); err != nil {
		t.Fatalf("second finalize: %v", err)
	}
	if !writer.closed {
		t.Fatalf("writer should be closed after finalize")
	}
}

// TestEmptySegmentNotIndexed verifies that sealing an empty segment (rotation
// with no frames written) does not record a bogus index.
func TestEmptySegmentNotIndexed(t *testing.T) {
	directory := t.TempDir()
	operationID := "op-empty"
	catalog := journal.NewCaptureCatalog()

	writer, err := OpenWriter(directory, operationID, 1<<20, catalog)
	if err != nil {
		t.Fatal(err)
	}
	// Finalize with nothing written: no index should be recorded.
	if err := writer.Finalize(context.Background(), 3*time.Second); err != nil {
		t.Fatalf("finalize: %v", err)
	}
	if indexes := catalog.List(operationID); len(indexes) != 0 {
		t.Fatalf("expected no index for empty segment, got %d", len(indexes))
	}
}

// guardWriterClosed returns true if the error indicates the writer was closed.
func guardWriterClosed(err error) bool { return errors.Is(err, ErrWriterClosed) }
