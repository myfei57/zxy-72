package pump

import (
	"errors"

	"desalplant/internal/ro"
)

var ErrFlowNotReady = errors.New("membrane flow not confirmed")

func (p *Pump) Ramp(m *ro.Membrane, target float64) error {
	gate := ro.NewFlowGate(m.MinFlow)
	if err := gate.Confirm(m.Flow); err != nil {
		return err
	}
	if !gate.Ready() {
		return ErrFlowNotReady
	}
	if target <= 0 {
		return ErrFlowNotReady
	}
	p.Pressure = target
	m.Pressurize(target)
	if m.Cracked {
		return errors.New("membrane cracked during pressure ramp")
	}
	return nil
}
