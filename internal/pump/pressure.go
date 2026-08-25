package pump

import "desalplant/internal/brine"

func (p *Pump) RampPressure(v *brine.Valve, target float64) error {
	p.Pressure = target
	v.Pressurize(target)
	v.OpenValve()
	return nil
}
