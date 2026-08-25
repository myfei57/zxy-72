package ro

import "fmt"

type Membrane struct {
	Flow        float64
	MinFlow     float64
	Cracked     bool
	Pressurized bool
}

// NewMembrane initializes a membrane train with a starting flow and the
// minimum feed flow required to build pressure safely. The flow given here is
// only the initial reading; the high-pressure pump flow gate must re-read it
// after feed is ramped, via UpdateFlow, so pressure is never built against a
// stale value.
func NewMembrane(flow float64, minFlow float64) *Membrane {
	return &Membrane{Flow: flow, MinFlow: minFlow}
}

// UpdateFlow applies the feed flow now reaching the membrane train. It is the
// bridge between the feed ramp and the high-pressure pump flow gate: every
// downstream reader (FlowReady, FlowCheck.Ready, Pressurize's leak guard and
// the alarm state) works off the live value rather than the nominal one set
// at construction. It is non-destructive and may be retried as flow rises.
func (m *Membrane) UpdateFlow(flow float64) {
	if flow < 0 {
		flow = 0
	}
	m.Flow = flow
}

// FlowReady reports whether the membrane feed flow has reached the minimum
// required to build pressure safely. The high-pressure pump ramp must verify
// this before pressurizing, otherwise the pressure vessel leaks.
func (m *Membrane) FlowReady() bool {
	return m.Flow >= m.MinFlow
}

// Pressurize builds pressure across the membrane train. If pressure is
// requested while feed flow is below the minimum, the pressure vessel leaks
// and the membrane is marked cracked; the caller must verify flow first.
func (m *Membrane) Pressurize(pressure float64) {
	m.Pressurized = true
	if pressure > 0 && m.Flow < m.MinFlow {
		m.Cracked = true
	}
}

func (m *Membrane) String() string {
	return fmt.Sprintf("flow=%.1f min=%.1f cracked=%t", m.Flow, m.MinFlow, m.Cracked)
}
