package model

import (
	"fmt"
	"strings"
)

type RunPhase string

const (
	PhaseMounted  RunPhase = "mounted"
	PhaseArmed    RunPhase = "armed"
	PhaseIdle     RunPhase = "idle"
	PhaseRamping  RunPhase = "ramping"
	PhaseHolding  RunPhase = "holding"
	PhaseAborting RunPhase = "aborting"
	PhaseCooling  RunPhase = "cooling"
	PhaseComplete RunPhase = "complete"
)

var phaseOrder = []RunPhase{
	PhaseMounted,
	PhaseArmed,
	PhaseIdle,
	PhaseRamping,
	PhaseHolding,
	PhaseAborting,
	PhaseCooling,
	PhaseComplete,
}

func ParseRunPhase(value string) (RunPhase, error) {
	candidate := RunPhase(strings.ToLower(strings.TrimSpace(value)))
	for _, phase := range phaseOrder {
		if candidate == phase {
			return phase, nil
		}
	}
	return "", fmt.Errorf("unknown run phase %q", value)
}

func (p RunPhase) CanTransition(next RunPhase) bool {
	if p == next {
		return true
	}
	if next == PhaseAborting && p != PhaseComplete {
		return true
	}
	for index, phase := range phaseOrder {
		if phase != p || index+1 >= len(phaseOrder) {
			continue
		}
		return phaseOrder[index+1] == next
	}
	return false
}

func RunPhases() []RunPhase {
	return append([]RunPhase(nil), phaseOrder...)
}
