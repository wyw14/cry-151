package engine

import "testing"

func TestDeviceProtocolRoundTrip(t *testing.T) {
	abortInput := AbortMessage{Generation: 91, Session: 17}
	abortOutput, err := DecodeAbortMessage(EncodeAbortMessage(abortInput))
	if err != nil || abortOutput != abortInput {
		t.Fatalf("abort message mismatch: %#v, %v", abortOutput, err)
	}
	throttleInput := ThrottleMessage{Percent: 41.75, Session: 99}
	throttleOutput, err := DecodeThrottleMessage(EncodeThrottleMessage(throttleInput))
	if err != nil || throttleOutput != throttleInput {
		t.Fatalf("throttle message mismatch: %#v, %v", throttleOutput, err)
	}
}
