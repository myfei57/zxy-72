package ro

import "errors"

// ErrFlowLow is returned when membrane feed flow is below the minimum required
// to build pressure safely. The high-pressure pump must not ramp until flow is
// adequate, otherwise the membrane pressure vessel leaks.
var ErrFlowLow = errors.New("membrane flow below minimum")

type FlowCheck struct {
	Reading float64
}

func (c *FlowCheck) Measure(m *Membrane) float64 {
	c.Reading = m.Flow
	return c.Reading
}

// Ready reports whether the measured membrane flow meets the minimum
// required to safely build pressure. It is the gate the high-pressure
// pump ramp must pass before pressurizing the membranes.
func (c *FlowCheck) Ready(m *Membrane) bool {
	return c.Measure(m) >= m.MinFlow
}
