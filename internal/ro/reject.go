package ro

type Permeate struct {
	Conductivity float64
	MaxCond      float64
	Rejecting    bool
	recovered    bool
}

func NewPermeate(maxCond float64) *Permeate {
	return &Permeate{MaxCond: maxCond, Rejecting: true}
}

func (p *Permeate) UpdateConductivity(c float64) {
	p.Conductivity = c
	if c <= p.MaxCond {
		p.Rejecting = false
		p.recovered = true
	} else {
		p.Rejecting = true
		p.recovered = false
	}
}

func (p *Permeate) Recovered() bool {
	return p.recovered
}

func (p *Permeate) RejectingNow() bool {
	return p.Rejecting
}

func (p *Permeate) ConductivityNormal() bool {
	return p.Conductivity <= p.MaxCond
}
