package calibration

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/wyw14/cry-151/internal/model"
)

type Source interface {
	Load(context.Context) (model.Calibration, error)
}

type FileSource struct {
	path string
}

func NewFileSource(path string) *FileSource {
	return &FileSource{path: path}
}

func (s *FileSource) Load(ctx context.Context) (model.Calibration, error) {
	select {
	case <-ctx.Done():
		return model.Calibration{}, ctx.Err()
	default:
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		return model.Calibration{}, err
	}
	var result model.Calibration
	if err := json.Unmarshal(data, &result); err != nil {
		return model.Calibration{}, fmt.Errorf("decode calibration: %w", err)
	}
	if result.RevisionID == "" || result.EngineFamily == "" {
		return model.Calibration{}, fmt.Errorf("calibration identity is incomplete")
	}
	return result, nil
}
