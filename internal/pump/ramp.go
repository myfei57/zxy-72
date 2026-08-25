package pump

import (
	"desalplant/internal/ro"
)

// FlowGate is the pre-pressurization interlock for the high-pressure pump.
// It measures membrane flow and must pass before the pump is allowed to ramp
// pressure, mirroring the valve/stop/rinse gates used elsewhere in the plant.
type FlowGate struct {
	check  *ro.FlowCheck
	passed bool
}

func NewFlowGate() *FlowGate {
	return &FlowGate{check: &ro.FlowCheck{}}
}

// Verify measures membrane flow and records whether it meets the minimum.
// It is non-destructive: it never pressurizes, so it may be retried until
// flow arrives. On insufficient flow it returns ro.ErrFlowLow.
func (g *FlowGate) Verify(m *ro.Membrane) error {
	if !g.check.Ready(m) {
		return ro.ErrFlowLow
	}
	g.passed = true
	return nil
}

// Passed reports whether a prior Verify succeeded.
func (g *FlowGate) Passed() bool {
	return g.passed
}

// Ramp raises the high-pressure pump to the target pressure and pressurizes
// the membrane train. The membrane flow interlock must pass first: pressure
// is only built once feed flow meets the membrane minimum, so a vessel can no
// longer be pressurized against insufficient flow. Both Verify and Ramp are
// non-destructive until they pass, so callers may retry once flow arrives.
func (p *Pump) Ramp(m *ro.Membrane, target float64) error {
	gate := NewFlowGate()
	if err := gate.Verify(m); err != nil {
		return err
	}
	p.Pressure = target
	m.Pressurize(target)
	return nil
}
