package nordic

import (
	"fmt"
	"sort"
	"time"
)

type Region string

const (
	RegionSweden  Region = "se-stockholm"
	RegionFinland Region = "fi-helsinki"
	RegionDenmark Region = "dk-copenhagen"
)

type NodeState struct {
	Region      Region
	ClockOffset time.Duration
	RTT         time.Duration
	MaxRTT      time.Duration
	Healthy     bool
}

type TickEvent struct {
	Tick        int
	Region      Region
	AdjustedRTT time.Duration
	Status      string
}

type SimulationReport struct {
	Seed         int64
	TotalTicks   int
	DegradedHits int
	Events       []TickEvent
}

type Simulator struct {
	nodes map[Region]NodeState
}

func NewSimulator() *Simulator {
	return &Simulator{
		nodes: map[Region]NodeState{
			RegionSweden: {
				Region:      RegionSweden,
				ClockOffset: 2 * time.Millisecond,
				RTT:         12 * time.Millisecond,
				MaxRTT:      45 * time.Millisecond,
				Healthy:     true,
			},
			RegionFinland: {
				Region:      RegionFinland,
				ClockOffset: -3 * time.Millisecond,
				RTT:         15 * time.Millisecond,
				MaxRTT:      45 * time.Millisecond,
				Healthy:     true,
			},
			RegionDenmark: {
				Region:      RegionDenmark,
				ClockOffset: 4 * time.Millisecond,
				RTT:         14 * time.Millisecond,
				MaxRTT:      45 * time.Millisecond,
				Healthy:     true,
			},
		},
	}
}

func (s *Simulator) InjectLatency(region Region, extra time.Duration) error {
	n, ok := s.nodes[region]
	if !ok {
		return fmt.Errorf("unknown nordic region: %s", region)
	}
	n.RTT += extra
	s.nodes[region] = n
	return nil
}

func (s *Simulator) Run(seed int64, ticks int) SimulationReport {
	if ticks < 0 {
		ticks = 0
	}

	regions := make([]Region, 0, len(s.nodes))
	for r := range s.nodes {
		regions = append(regions, r)
	}
	sort.Slice(regions, func(i, j int) bool {
		return string(regions[i]) < string(regions[j])
	})

	report := SimulationReport{
		Seed:       seed,
		TotalTicks: ticks,
		Events:     make([]TickEvent, 0, ticks*len(regions)),
	}

	for t := 1; t <= ticks; t++ {
		for _, r := range regions {
			n := s.nodes[r]
			jitter := time.Duration(((int64(t)*17 + seed) % 7)) * time.Millisecond
			if jitter < 0 {
				jitter = -jitter
			}
			effectiveRTT := n.RTT + jitter
			if n.ClockOffset > 0 {
				effectiveRTT += n.ClockOffset / 2
			}

			status := "HEALTHY"
			if !n.Healthy || effectiveRTT > n.MaxRTT {
				status = "DEGRADED_LATENCY_BUDGET"
				report.DegradedHits++
			}

			report.Events = append(report.Events, TickEvent{
				Tick:        t,
				Region:      r,
				AdjustedRTT: effectiveRTT,
				Status:      status,
			})
		}
	}

	return report
}
