package telemetry

import (
	"encoding/binary"
	"errors"
	"math"
	"time"

	"github.com/wyw14/cry-151/internal/model"
)

var ErrMalformedDatagram = errors.New("malformed telemetry datagram")

const fixedPayloadSize = 45

func EncodeFrame(frame model.TelemetryFrame) ([]byte, error) {
	if len(frame.Source) > 31 {
		return nil, ErrMalformedDatagram
	}
	payload := make([]byte, fixedPayloadSize+len(frame.Source))
	binary.BigEndian.PutUint16(payload[0:2], uint16(len(payload)))
	payload[2] = byte(len(frame.Source))
	copy(payload[3:], frame.Source)
	offset := 3 + len(frame.Source)
	binary.BigEndian.PutUint16(payload[offset:offset+2], frame.Sequence)
	offset += 2
	binary.BigEndian.PutUint64(payload[offset:offset+8], uint64(frame.ReceivedAt.UnixNano()))
	offset += 8
	for _, value := range []float64{frame.RPM, frame.Temperature, frame.Vibration, frame.Pressure} {
		binary.BigEndian.PutUint64(payload[offset:offset+8], math.Float64bits(value))
		offset += 8
	}
	return payload, nil
}

func decodeFrame(payload []byte, target *model.TelemetryFrame) error {
	if len(payload) < fixedPayloadSize+1 {
		return ErrMalformedDatagram
	}
	declared := int(binary.BigEndian.Uint16(payload[0:2]))
	nameLength := int(payload[2])
	if declared != len(payload) || nameLength < 1 || fixedPayloadSize+nameLength != len(payload) {
		return ErrMalformedDatagram
	}
	target.Source = string(payload[3 : 3+nameLength])
	offset := 3 + nameLength
	target.Sequence = binary.BigEndian.Uint16(payload[offset : offset+2])
	offset += 2
	target.ReceivedAt = time.Unix(0, int64(binary.BigEndian.Uint64(payload[offset:offset+8]))).UTC()
	offset += 8
	values := []*float64{&target.RPM, &target.Temperature, &target.Vibration, &target.Pressure}
	for _, value := range values {
		*value = math.Float64frombits(binary.BigEndian.Uint64(payload[offset : offset+8]))
		offset += 8
	}
	target.Raw = append(target.Raw[:0], payload...)
	if target.Channels == nil {
		target.Channels = make(map[string]float64)
	}
	target.Channels["rpm"] = target.RPM
	target.Channels["temperature"] = target.Temperature
	target.Channels["vibration"] = target.Vibration
	target.Channels["pressure"] = target.Pressure
	return target.Validate()
}
