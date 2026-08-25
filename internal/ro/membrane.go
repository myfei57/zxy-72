package ro

import "fmt"

type Membrane struct {
	Flow        float64
	MinFlow     float64
	Cracked     bool
	Pressurized bool
}

func NewMembrane(flow float64, minFlow float64) *Membrane {
	return &Membrane{Flow: flow, MinFlow: minFlow}
}

func (m *Membrane) Pressurize(pressure float64) {
	m.Pressurized = true
	if pressure > 0 && m.Flow < m.MinFlow {
		m.Cracked = true
	}
}

func (m *Membrane) String() string {
	return fmt.Sprintf("flow=%.1f min=%.1f cracked=%t", m.Flow, m.MinFlow, m.Cracked)
}
