package engine

import (
	"encoding/binary"
	"errors"
	"math"
)

var ErrInvalidDeviceMessage = errors.New("invalid device message")

type AbortMessage struct {
	Generation uint64
	Session    uint64
}

func EncodeAbortMessage(message AbortMessage) []byte {
	encoded := make([]byte, 17)
	encoded[0] = 0xA7
	binary.BigEndian.PutUint32(encoded[1:5], uint32(message.Generation))
	binary.BigEndian.PutUint64(encoded[9:17], message.Session)
	return encoded
}

func DecodeAbortMessage(encoded []byte) (AbortMessage, error) {
	if len(encoded) != 17 || encoded[0] != 0xA7 {
		return AbortMessage{}, ErrInvalidDeviceMessage
	}
	return AbortMessage{
		Generation: uint64(binary.BigEndian.Uint32(encoded[1:5])),
		Session:    binary.BigEndian.Uint64(encoded[9:17]),
	}, nil
}

type ThrottleMessage struct {
	Percent float64
	Session uint64
}

func EncodeThrottleMessage(message ThrottleMessage) []byte {
	encoded := make([]byte, 17)
	encoded[0] = 0x54
	binary.BigEndian.PutUint64(encoded[1:9], math.Float64bits(message.Percent))
	binary.BigEndian.PutUint64(encoded[9:17], message.Session)
	return encoded
}

func DecodeThrottleMessage(encoded []byte) (ThrottleMessage, error) {
	if len(encoded) != 17 || encoded[0] != 0x54 {
		return ThrottleMessage{}, ErrInvalidDeviceMessage
	}
	return ThrottleMessage{
		Percent: math.Float64frombits(binary.BigEndian.Uint64(encoded[1:9])),
		Session: binary.BigEndian.Uint64(encoded[9:17]),
	}, nil
}
