package limit

import (
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

type DecisionLog struct {
	mu        sync.RWMutex
	capacity  int
	decisions []model.LimitDecision
}

func NewDecisionLog(capacity int) *DecisionLog {
	if capacity < 1 {
		capacity = 1
	}
	return &DecisionLog{capacity: capacity}
}

func (l *DecisionLog) Add(decision model.LimitDecision) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.decisions = append(l.decisions, decision)
	if len(l.decisions) > l.capacity {
		l.decisions = append([]model.LimitDecision(nil), l.decisions[len(l.decisions)-l.capacity:]...)
	}
}

func (l *DecisionLog) Recent() []model.LimitDecision {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return append([]model.LimitDecision(nil), l.decisions...)
}

func (l *DecisionLog) Last() (model.LimitDecision, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if len(l.decisions) == 0 {
		return model.LimitDecision{}, false
	}
	return l.decisions[len(l.decisions)-1], true
}
