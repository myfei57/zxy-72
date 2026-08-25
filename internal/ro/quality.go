package ro

type PermeateGrade struct {
	Grade string
	Safe  bool
}

func (p *Permeate) Grade() PermeateGrade {
	if p.Conductivity <= p.MaxCond {
		return PermeateGrade{Grade: "acceptable", Safe: true}
	}
	return PermeateGrade{Grade: "reject", Safe: false}
}

func (p *Permeate) Safe(maxCond float64) bool {
	return p.Conductivity <= maxCond
}
