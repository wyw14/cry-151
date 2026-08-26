package model

import (
	"errors"
	"time"
)

var ErrInvalidTelemetry = errors.New("invalid telemetry frame")

type TelemetryFrame struct {
	Source      string             `json:"source"`
	Sequence    uint16             `json:"sequence"`
	Extended    uint64             `json:"extended_sequence"`
	ReceivedAt  time.Time          `json:"received_at"`
	RPM         float64            `json:"rpm"`
	Temperature float64            `json:"temperature"`
	Vibration   float64            `json:"vibration"`
	Pressure    float64            `json:"pressure"`
	Channels    map[string]float64 `json:"channels"`
	Raw         []byte             `json:"-"`
}

func (f *TelemetryFrame) Reset() {
	f.Source = ""
	f.Sequence = 0
	f.Extended = 0
	f.ReceivedAt = time.Time{}
	f.RPM = 0
	f.Temperature = 0
	f.Vibration = 0
	f.Pressure = 0
	clear(f.Channels)
	f.Raw = f.Raw[:0]
}

func (f TelemetryFrame) Clone() TelemetryFrame {
	clone := f
	clone.Raw = append([]byte(nil), f.Raw...)
	clone.Channels = make(map[string]float64, len(f.Channels))
	for key, value := range f.Channels {
		clone.Channels[key] = value
	}
	return clone
}

func (f TelemetryFrame) Validate() error {
	if f.Source == "" || f.ReceivedAt.IsZero() {
		return ErrInvalidTelemetry
	}
	if f.RPM < 0 || f.Temperature < -100 || f.Pressure < 0 {
		return ErrInvalidTelemetry
	}
	return nil
}
