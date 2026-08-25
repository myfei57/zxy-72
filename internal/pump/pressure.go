package pump

import (
	"errors"

	"desalplant/internal/brine"
)

func (p *Pump) RampPressure(v *brine.Valve, target float64) error {
	gate := brine.NewValveGate()
	if err := gate.Open(v); err != nil {
		return err
	}
	if !gate.Ready() {
		return errors.New("brine valve gate not ready")
	}
	p.Pressure = target
	v.Pressurize(target)
	return nil
}
