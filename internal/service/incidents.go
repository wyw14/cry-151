package service

import (
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-151/internal/model"
)

type IncidentStore struct {
	mu        sync.RWMutex
	incidents map[string]model.Incident
}

func NewIncidentStore() *IncidentStore {
	return &IncidentStore{incidents: make(map[string]model.Incident)}
}

func (s *IncidentStore) Open(operationID, severity, kind, message string, at time.Time) model.Incident {
	s.mu.Lock()
	defer s.mu.Unlock()
	incident := model.Incident{
		ID:          uuid.NewString(),
		OperationID: operationID,
		Severity:    severity,
		Kind:        kind,
		Message:     message,
		OccurredAt:  at.UTC(),
	}
	s.incidents[incident.ID] = incident
	return incident
}

func (s *IncidentStore) Resolve(id string, at time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	incident, exists := s.incidents[id]
	if !exists || incident.ResolvedAt != nil {
		return false
	}
	resolved := at.UTC()
	incident.ResolvedAt = &resolved
	s.incidents[id] = incident
	return true
}

func (s *IncidentStore) List() []model.Incident {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Incident, 0, len(s.incidents))
	for _, incident := range s.incidents {
		result = append(result, incident)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].OccurredAt.After(result[j].OccurredAt)
	})
	return result
}
