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
	// The pressure ramp is the high-pressure pump's run transition: the
	// pump is now actively pressurizing the membrane. Mark it running so
	// the shutdown flush reads a live pump state instead of "already
	// stopped", which would let the flush run against a dead pump and leave
	// brine-side salts to crystallize on the membrane surface.
	p.Running = true
	p.Stopped = false
	return nil
}
