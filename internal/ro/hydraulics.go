package ro

type Flux struct {
	Permeate float64
	Area     float64
}

func (f Flux) LMH() float64 {
	if f.Area <= 0 {
		return 0
	}
	return f.Permeate / f.Area
}

func (m *Membrane) Recovery(feed float64) float64 {
	if feed <= 0 {
		return 0
	}
	return m.Flow / feed * 100
}

type PressureVessel struct {
	Elements int
	Active   int
}

func (v *PressureVessel) Packed() float64 {
	if v.Elements == 0 {
		return 0
	}
	return float64(v.Active) / float64(v.Elements)
}

func (v *PressureVessel) DeadEnd() bool {
	return v.Active == 0
}

type ConcentrationPolarization struct {
	Feed float64
	Brine float64
}

func (c ConcentrationPolarization) Factor() float64 {
	if c.Feed <= 0 {
		return 0
	}
	return c.Brine / c.Feed
}
