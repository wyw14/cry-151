package telemetry

import (
	"testing"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

func TestFrameCodecAndSequenceExpansion(t *testing.T) {
	reorderer := NewReorderer()
	for index, sequence := range []uint16{10, 11, 12, 13} {
		input := model.TelemetryFrame{
			Source:      "rack-a",
			Sequence:    sequence,
			ReceivedAt:  time.Unix(int64(index+1), 0).UTC(),
			RPM:         2400,
			Temperature: 510,
			Vibration:   2.5,
			Pressure:    34,
		}
		payload, err := EncodeFrame(input)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := NewReceiver(2048).Decode(payload)
		if err != nil {
			t.Fatal(err)
		}
		ordered, accepted := reorderer.Accept(decoded)
		if !accepted {
			t.Fatalf("sequence %d was rejected", sequence)
		}
		if index > 0 && ordered.Extended != uint64(10+index) {
			t.Fatalf("extended sequence did not advance: %d", ordered.Extended)
		}
	}
}

// TestReordererSequenceWraparound reproduces the freeze reported after a long
// run: once the 16-bit source sequence rolls from 65535 back to 0, frames must
// keep advancing instead of being rejected as stale, and the extended counter
// must keep climbing monotonically past 65535.
func TestReordererSequenceWraparound(t *testing.T) {
	reorderer := NewReorderer()
	advance := func(seq uint16) (model.TelemetryFrame, bool) {
		return reorderer.Accept(model.TelemetryFrame{
			Source:      "rack-a",
			Sequence:    seq,
			ReceivedAt:  time.Unix(1, 0).UTC(),
			RPM:         2400,
			Temperature: 510,
			Vibration:   2.5,
			Pressure:    34,
		})
	}
	// Establish the high-water mark just before the wraparound.
	if _, ok := advance(65533); !ok {
		t.Fatal("sequence 65533 was rejected")
	}
	if _, ok := advance(65534); !ok {
		t.Fatal("sequence 65534 was rejected")
	}
	ordered, ok := advance(65535)
	if !ok {
		t.Fatal("sequence 65535 was rejected")
	}
	if ordered.Extended != 65535 {
		t.Fatalf("extended before wrap = %d, want 65535", ordered.Extended)
	}
	// The previously failing case: 0..2 must NOT be treated as stale after the
	// wraparound, and extended must continue past 65535.
	for i, seq := range []uint16{0, 1, 2} {
		ordered, ok := advance(seq)
		if !ok {
			t.Fatalf("wrapped sequence %d was rejected as stale", seq)
		}
		if got, want := ordered.Extended, uint64(65535+1+i); got != want {
			t.Fatalf("extended after wrap = %d, want %d", got, want)
		}
	}
	// A duplicate of the last sequence is still stale.
	if _, ok := advance(2); ok {
		t.Fatal("duplicate sequence 2 was accepted")
	}
	// A large backward jump (back to 65500) is treated as stale/ambiguous.
	if _, ok := advance(65500); ok {
		t.Fatal("backward jump to 65500 was accepted")
	}
	// The monotonic extended values fed downstream must keep climbing.
	ordered, ok = advance(3)
	if !ok || ordered.Extended != 65539 {
		t.Fatalf("extended after resume = %d (accepted=%v), want 65539", ordered.Extended, ok)
	}
}

