package pump

import "desalplant/internal/ro"

func (p *Pump) Ramp(m *ro.Membrane, target float64) error {
	p.Pressure = target
	m.Pressurize(target)
	return nil
}
