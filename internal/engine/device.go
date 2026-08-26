package engine

import (
	"errors"
	"sync"
	"time"
)

var ErrDuplicateGeneration = errors.New("duplicate generation")

type DeviceFeedback struct {
	Accepted    bool      `json:"accepted"`
	Completed   bool      `json:"completed"`
	Generation  uint64    `json:"generation"`
	Throttle    float64   `json:"throttle"`
	ReceivedAt  time.Time `json:"received_at"`
	Description string    `json:"description"`
}

type Device struct {
	mu             sync.Mutex
	serial         string
	lastGeneration map[uint64]uint64
	throttle       float64
	feedback       []DeviceFeedback
}

func NewDevice(serial string) *Device {
	return &Device{
		serial:         serial,
		lastGeneration: make(map[uint64]uint64),
	}
}

func (d *Device) ApplyAbort(encoded []byte, at time.Time) (DeviceFeedback, error) {
	message, err := DecodeAbortMessage(encoded)
	if err != nil {
		return DeviceFeedback{}, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if last, exists := d.lastGeneration[message.Session]; exists && message.Generation <= last {
		return DeviceFeedback{
			Accepted:    false,
			Completed:   false,
			Generation:  message.Generation,
			Throttle:    d.throttle,
			ReceivedAt:  at.UTC(),
			Description: "duplicate generation",
		}, ErrDuplicateGeneration
	}
	d.lastGeneration[message.Session] = message.Generation
	d.throttle = 0
	feedback := DeviceFeedback{
		Accepted:    true,
		Completed:   true,
		Generation:  message.Generation,
		Throttle:    d.throttle,
		ReceivedAt:  at.UTC(),
		Description: "fuel cutoff complete",
	}
	d.feedback = append(d.feedback, feedback)
	return feedback, nil
}

func (d *Device) ApplyThrottle(encoded []byte, at time.Time) (DeviceFeedback, error) {
	message, err := DecodeThrottleMessage(encoded)
	if err != nil {
		return DeviceFeedback{}, err
	}
	if message.Percent < 0 || message.Percent > 100 {
		return DeviceFeedback{}, errors.New("throttle outside range")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.throttle = message.Percent
	feedback := DeviceFeedback{
		Accepted:    true,
		Completed:   true,
		Throttle:    d.throttle,
		ReceivedAt:  at.UTC(),
		Description: "throttle applied",
	}
	d.feedback = append(d.feedback, feedback)
	return feedback, nil
}

func (d *Device) State() (string, float64, []DeviceFeedback) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.serial, d.throttle, append([]DeviceFeedback(nil), d.feedback...)
}
