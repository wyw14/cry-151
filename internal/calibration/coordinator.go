package calibration

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

var ErrCalibrationUnavailable = errors.New("calibration unavailable")

type Manager struct {
	mu        sync.Mutex
	once      sync.Once
	source    Source
	cached    *model.Calibration
	cachedErr error
	loading   bool
	waiters   *sync.Cond
	attempts  uint64
}

func NewManager(source Source) *Manager {
	manager := &Manager{source: source}
	manager.waiters = sync.NewCond(&manager.mu)
	return manager
}

func (m *Manager) Current(ctx context.Context) (model.Calibration, error) {
	m.once.Do(func() {
		loaded, err := m.source.Load(ctx)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.attempts++
		m.cachedErr = err
		if err == nil {
			clone := loaded.Clone()
			m.cached = &clone
		}
	})
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cachedErr != nil {
		return model.Calibration{}, errors.Join(ErrCalibrationUnavailable, m.cachedErr)
	}
	return m.cached.Clone(), nil
}

func (m *Manager) Invalidate(revisionID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cached == nil || (revisionID != "" && m.cached.RevisionID != revisionID) {
		return false
	}
	m.cached = nil
	return true
}

func (m *Manager) Attempts() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.attempts
}
