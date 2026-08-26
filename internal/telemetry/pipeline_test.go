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
