package capture

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"

	"github.com/wyw14/cry-151/internal/model"
)

type Reader struct {
	directory string
}

func NewReader(directory string) *Reader {
	return &Reader{directory: directory}
}

func (r *Reader) Frames() ([]model.TelemetryFrame, error) {
	paths, err := filepath.Glob(filepath.Join(r.directory, "capture-*.ndjson"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	frames := make([]model.TelemetryFrame, 0)
	for _, path := range paths {
		items, err := readSegment(path)
		if err != nil {
			return nil, err
		}
		frames = append(frames, items...)
	}
	return frames, nil
}

func readSegment(path string) ([]model.TelemetryFrame, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	frames := make([]model.TelemetryFrame, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var frame model.TelemetryFrame
		if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
			return nil, err
		}
		if len(frames) > 0 && frame.Extended <= frames[len(frames)-1].Extended {
			return nil, errors.New("capture sequence is not monotonic")
		}
		frames = append(frames, frame)
	}
	return frames, scanner.Err()
}
