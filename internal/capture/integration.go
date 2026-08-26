package capture

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/wyw14/cry-151/internal/journal"
	"github.com/wyw14/cry-151/internal/model"
)

type Manager struct {
	mu      sync.RWMutex
	root    string
	catalog *journal.CaptureCatalog
	writers map[string]*Writer
	active  string
}

func NewManager(root string, catalog *journal.CaptureCatalog) *Manager {
	return &Manager{root: root, catalog: catalog, writers: make(map[string]*Writer)}
}

func (m *Manager) Start(operationID string, maxBytes int64) (*Writer, error) {
	writer, err := OpenWriter(filepath.Join(m.root, operationID), operationID, maxBytes, m.catalog)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writers[operationID] = writer
	m.active = operationID
	return writer, nil
}

func (m *Manager) Finalize(ctx context.Context, operationID string, timeout time.Duration) error {
	m.mu.RLock()
	writer := m.writers[operationID]
	m.mu.RUnlock()
	if writer == nil {
		return ErrWriterClosed
	}
	if err := writer.Finalize(ctx, timeout); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.writers, operationID)
	if m.active == operationID {
		m.active = ""
	}
	m.mu.Unlock()
	return nil
}

func (m *Manager) Active(operationID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, exists := m.writers[operationID]
	return exists
}

func (m *Manager) CurrentIndex(operationID string) (model.CaptureIndex, bool) {
	m.mu.RLock()
	writer := m.writers[operationID]
	m.mu.RUnlock()
	if writer == nil {
		return model.CaptureIndex{}, false
	}
	return writer.CurrentIndex(), true
}

func (m *Manager) Consume(ctx context.Context, frame model.TelemetryFrame) error {
	m.mu.RLock()
	writer := m.writers[m.active]
	m.mu.RUnlock()
	if writer == nil {
		return ErrWriterClosed
	}
	return writer.Consume(ctx, frame)
}

func (m *Manager) CloseAll(timeout time.Duration) error {
	m.mu.RLock()
	operationIDs := make([]string, 0, len(m.writers))
	for operationID := range m.writers {
		operationIDs = append(operationIDs, operationID)
	}
	m.mu.RUnlock()
	for _, operationID := range operationIDs {
		if err := m.Finalize(context.Background(), operationID, timeout); err != nil {
			return err
		}
	}
	return nil
}
