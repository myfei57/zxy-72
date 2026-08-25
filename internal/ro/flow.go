package ro

import "errors"

var errFlowBelowMinimum = errors.New("membrane flow below minimum")

type FlowGate struct {
	min   float64
	ready bool
}

func NewFlowGate(min float64) *FlowGate {
	return &FlowGate{min: min}
}

func (g *FlowGate) Confirm(flow float64) error {
	if flow < g.min {
		g.ready = false
		return errFlowBelowMinimum
	}
	g.ready = true
	return nil
}

func (g *FlowGate) Ready() bool {
	return g.ready
}

type FlowCheck struct {
	Reading float64
}

func (c *FlowCheck) Measure(m *Membrane) float64 {
	c.Reading = m.Flow
	return c.Reading
}
