package ro

type Permeate struct {
	Conductivity float64
	MaxCond      float64
	Rejecting    bool
}

func NewPermeate(maxCond float64) *Permeate {
	return &Permeate{MaxCond: maxCond, Rejecting: true}
}

// UpdateConductivity records the latest permeate conductivity and refreshes the
// off-spec latch. The latch trips whenever conductivity exceeds MaxCond and is
// cleared the instant it falls back within the acceptable range, so an alarm
// reset is never required to stop dumping on-spec permeate.
func (p *Permeate) UpdateConductivity(c float64) {
	p.Conductivity = c
	p.Rejecting = c > p.MaxCond
}
