package calibration

import (
	"context"
	"errors"
	"sync"

	"github.com/wyw14/cry-151/internal/model"
)

var ErrCalibrationUnavailable = errors.New("calibration unavailable")

type Manager struct {
	mu       sync.Mutex
	source   Source
	cached   *model.Calibration
	loading  bool
	waiters  *sync.Cond
	attempts uint64
}

func NewManager(source Source) *Manager {
	manager := &Manager{source: source}
	manager.waiters = sync.NewCond(&manager.mu)
	return manager
}

func (m *Manager) Current(ctx context.Context) (model.Calibration, error) {
	m.mu.Lock()
	for m.loading {
		m.waiters.Wait()
		if err := ctx.Err(); err != nil {
			m.mu.Unlock()
			return model.Calibration{}, err
		}
	}
	if m.cached != nil {
		result := m.cached.Clone()
		m.mu.Unlock()
		return result, nil
	}
	m.loading = true
	m.attempts++
	m.mu.Unlock()

	loaded, err := m.source.Load(ctx)

	m.mu.Lock()
	m.loading = false
	if err == nil {
		clone := loaded.Clone()
		m.cached = &clone
	}
	m.waiters.Broadcast()
	m.mu.Unlock()
	if err != nil {
		return model.Calibration{}, errors.Join(ErrCalibrationUnavailable, err)
	}
	return loaded.Clone(), nil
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
