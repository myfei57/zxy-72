package ro

type FlowCheck struct {
	Reading float64
}

func (c *FlowCheck) Measure(m *Membrane) float64 {
	c.Reading = m.Flow
	return c.Reading
}
