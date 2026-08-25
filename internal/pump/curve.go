package pump

import "errors"

var errInvalidEfficiency = errors.New("efficiency factor out of range")

func (p *Pump) Recalibrate(factor float64) error {
	if factor <= 0 || factor > 1 {
		return errInvalidEfficiency
	}
	p.efficiency = factor
	return nil
}

func (p *Pump) Efficiency() float64 {
	return p.efficiency
}
