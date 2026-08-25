package pump

import (
	"errors"

	"desalplant/internal/brine"
)

// ErrValveNotOpen means the brine valve failed to confirm open before
// pressurization, so the ramp was aborted to protect the membrane vessel.
var ErrValveNotOpen = errors.New("brine valve not confirmed open")

func (p *Pump) RampPressure(v *brine.Valve, target float64) error {
	// Open the concentrate path before any pressure is applied so the
	// membrane vessel never builds pressure against a blocked outlet.
	v.OpenValve()
	if !v.ConfirmOpen() {
		// Valve did not reach its open state (e.g. emergency held it shut).
		// Abort this ramp without pressurizing to avoid dead-heading the vessel.
		return ErrValveNotOpen
	}
	p.Pressure = target
	v.Pressurize(target)
	return nil
}
