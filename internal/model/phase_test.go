package model

import "testing"

func TestRunPhaseTransitions(t *testing.T) {
	if !PhaseMounted.CanTransition(PhaseArmed) {
		t.Fatal("mounted operation should be able to arm")
	}
	if !PhaseHolding.CanTransition(PhaseAborting) {
		t.Fatal("holding operation should be able to abort")
	}
	if PhaseComplete.CanTransition(PhaseMounted) {
		t.Fatal("completed operation must remain terminal")
	}
	phase, err := ParseRunPhase(" RAMPING ")
	if err != nil || phase != PhaseRamping {
		t.Fatalf("unexpected parsed phase: %q, %v", phase, err)
	}
}
