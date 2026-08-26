package limit

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

type Result interface {
	Allowed() bool
	Explanation() string
}

type Decision struct {
	permitted bool
	ruleID    string
	reason    string
	at        time.Time
}

func (d *Decision) Allowed() bool {
	return d.permitted
}

func (d *Decision) Explanation() string {
	return d.reason
}

func (d *Decision) Model() model.LimitDecision {
	return model.LimitDecision{
		Permitted: d.permitted,
		RuleID:    d.ruleID,
		Reason:    d.reason,
		At:        d.at,
	}
}

type Evaluator struct {
	mu    sync.RWMutex
	rules []model.LimitRule
}

func NewEvaluator(rules []model.LimitRule) *Evaluator {
	return &Evaluator{rules: append([]model.LimitRule(nil), rules...)}
}

func (e *Evaluator) ReplaceRules(rules []model.LimitRule) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.rules = append([]model.LimitRule(nil), rules...)
}

func (e *Evaluator) Evaluate(phase model.RunPhase, frame model.TelemetryFrame, at time.Time) Result {
	e.mu.RLock()
	defer e.mu.RUnlock()
	applicable := 0
	for _, rule := range e.rules {
		if !phaseAtLeast(phase, rule.MinimumPhase) {
			continue
		}
		applicable++
		value, exists := frame.Channels[rule.Metric]
		if !exists {
			continue
		}
		if value > rule.Maximum {
			return &Decision{
				permitted: false,
				ruleID:    rule.ID,
				reason:    fmt.Sprintf("%s %.3f exceeds %.3f", rule.Metric, value, rule.Maximum),
				at:        at.UTC(),
			}
		}
	}
	if applicable == 0 {
		return &Decision{permitted: true, reason: "no applicable rules", at: at.UTC()}
	}
	return &Decision{permitted: true, reason: "all applicable rules passed", at: at.UTC()}
}

func phaseAtLeast(current, minimum model.RunPhase) bool {
	positions := make(map[model.RunPhase]int)
	for index, phase := range model.RunPhases() {
		positions[phase] = index
	}
	return positions[current] >= positions[minimum]
}
