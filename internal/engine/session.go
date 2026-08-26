package engine

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrSessionClosed = errors.New("engine session is closed")

type Session struct {
	ID           string     `json:"id"`
	WireID       uint64     `json:"wire_id"`
	EngineSerial string     `json:"engine_serial"`
	OpenedAt     time.Time  `json:"opened_at"`
	ClosedAt     *time.Time `json:"closed_at,omitempty"`
	Sequence     uint64     `json:"sequence"`
	open         bool
}

type SessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	nextWire uint64
}

func NewSessionManager() *SessionManager {
	return &SessionManager{sessions: make(map[string]*Session)}
}

func (m *SessionManager) Connect(engineSerial string, at time.Time) Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextWire++
	session := &Session{
		ID:           uuid.NewString(),
		WireID:       m.nextWire,
		EngineSerial: engineSerial,
		OpenedAt:     at.UTC(),
		open:         true,
	}
	m.sessions[session.ID] = session
	return *session
}

func (m *SessionManager) Next(sessionID string) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	session, exists := m.sessions[sessionID]
	if !exists || !session.open {
		return 0, ErrSessionClosed
	}
	session.Sequence++
	return session.Sequence, nil
}

func (m *SessionManager) Close(sessionID string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	session, exists := m.sessions[sessionID]
	if !exists || !session.open {
		return ErrSessionClosed
	}
	closed := at.UTC()
	session.ClosedAt = &closed
	session.open = false
	return nil
}

func (m *SessionManager) Snapshot(sessionID string) (Session, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	session, exists := m.sessions[sessionID]
	if !exists {
		return Session{}, false
	}
	clone := *session
	if session.ClosedAt != nil {
		closed := *session.ClosedAt
		clone.ClosedAt = &closed
	}
	return clone, true
}
