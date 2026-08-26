package api

import "time"

type StreamStats struct {
	TimerAllocations uint64        `json:"timer_allocations"`
	FramesDelivered  uint64        `json:"frames_delivered"`
	IdleTimeout      time.Duration `json:"idle_timeout"`
}

func (s *Server) StreamStats() StreamStats {
	allocations, delivered := s.streams.Stats()
	return StreamStats{
		TimerAllocations: allocations,
		FramesDelivered:  delivered,
		IdleTimeout:      s.streams.idle,
	}
}
