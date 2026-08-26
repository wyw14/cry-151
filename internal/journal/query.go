package journal

import (
	"bufio"
	"encoding/json"
	"os"

	"github.com/wyw14/cry-151/internal/model"
)

func (s *Store) Recent(limit int) []model.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	if limit < 0 {
		limit = 0
	}
	start := len(s.recent) - limit
	if start < 0 {
		start = 0
	}
	result := make([]model.Event, len(s.recent)-start)
	copy(result, s.recent[start:])
	return result
}

func (s *Store) Replay(operationID string, after uint64) ([]model.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, err := os.Open(s.path)
	if os.IsNotExist(err) {
		return []model.Event{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	events := make([]model.Event, 0)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		var event model.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, err
		}
		if event.Sequence > after && (operationID == "" || event.OperationID == operationID) {
			events = append(events, event)
		}
	}
	return events, scanner.Err()
}

func (s *Store) Sequence() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sequence
}
