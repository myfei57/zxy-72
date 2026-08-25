package ro

type Permeate struct {
	Conductivity float64
	MaxCond      float64
	Rejecting    bool
}

func NewPermeate(maxCond float64) *Permeate {
	return &Permeate{MaxCond: maxCond, Rejecting: true}
}

func (p *Permeate) UpdateConductivity(c float64) {
	p.Conductivity = c
}
