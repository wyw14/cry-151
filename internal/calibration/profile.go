package calibration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-151/internal/model"
)

func EnsureDefault(path, family string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	calibration := model.Calibration{
		RevisionID:   uuid.NewString(),
		EngineFamily: family,
		LoadedAt:     time.Now().UTC(),
		LimitRules: []model.LimitRule{
			{ID: "vibration-critical", Metric: "vibration", Maximum: 8.5, MinimumPhase: model.PhaseIdle},
			{ID: "temperature-critical", Metric: "temperature", Maximum: 980, MinimumPhase: model.PhaseRamping},
		},
		ChannelScales: map[string]float64{"rpm": 1, "temperature": 1, "vibration": 1, "pressure": 1},
	}
	data, err := json.MarshalIndent(calibration, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
