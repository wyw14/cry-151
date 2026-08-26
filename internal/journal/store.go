package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-151/internal/model"
)

type Store struct {
	directory string
	path      string
	mu        sync.Mutex
	sequence  uint64
	recent    []model.Event
	maxRecent int
}

func Open(directory string, maxRecent int) (*Store, error) {
	if maxRecent < 1 {
		return nil, errors.New("maxRecent must be positive")
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, err
	}
	store := &Store{
		directory: directory,
		path:      filepath.Join(directory, "events.ndjson"),
		maxRecent: maxRecent,
	}
	if err := store.load(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) Append(operationID, kind string, value any) (model.Event, error) {
	payload, err := model.NewEventPayload(value)
	if err != nil {
		return model.Event{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	event := model.Event{
		ID:          uuid.NewString(),
		Sequence:    s.sequence + 1,
		OperationID: operationID,
		Kind:        kind,
		OccurredAt:  time.Now().UTC(),
		Payload:     payload,
	}
	file, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return model.Event{}, err
	}
	encoded, err := json.Marshal(event)
	if err == nil {
		_, err = fmt.Fprintf(file, "%s\n", encoded)
	}
	if syncErr := file.Sync(); err == nil {
		err = syncErr
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return model.Event{}, err
	}
	s.sequence = event.Sequence
	s.pushRecent(event)
	return event, nil
}

func (s *Store) load() error {
	file, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	buffer := make([]byte, 0, 64*1024)
	scanner.Buffer(buffer, 1024*1024)
	for scanner.Scan() {
		var event model.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return err
		}
		if event.Sequence <= s.sequence {
			return fmt.Errorf("event sequence %d is not monotonic", event.Sequence)
		}
		s.sequence = event.Sequence
		s.pushRecent(event)
	}
	return scanner.Err()
}

func (s *Store) pushRecent(event model.Event) {
	s.recent = append(s.recent, event)
	if len(s.recent) > s.maxRecent {
		copy(s.recent, s.recent[len(s.recent)-s.maxRecent:])
		s.recent = s.recent[:s.maxRecent]
	}
}
