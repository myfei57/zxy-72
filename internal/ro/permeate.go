package ro

type PermeateStats struct {
	FlowRate       float64
	RejectedVolume float64
}

func (p *Permeate) MeasureFlow(flow float64) PermeateStats {
	stats := PermeateStats{FlowRate: flow}
	if p.Rejecting {
		stats.RejectedVolume += flow
	}
	return stats
}

func (p *Permeate) RejectVolume(flow float64) float64 {
	if p.Rejecting {
		return flow
	}
	return 0
}
